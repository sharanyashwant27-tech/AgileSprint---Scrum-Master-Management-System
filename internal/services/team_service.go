package services

import (
	"errors"
	"time"

	"github.com/agilesprint/scrum-master/internal/models"
)

func (s *Service) CreateTeam(t *models.Team) error {
	if t.Name == "" {
		return errors.New("name required")
	}
	if t.CapacityHours <= 0 {
		t.CapacityHours = 160
	}
	return s.DB.Create(t).Error
}

func (s *Service) ListTeams(projectID uint) ([]models.Team, error) {
	var list []models.Team
	err := s.DB.Where("project_id = ?", projectID).
		Preload("Members.User").Order("id asc").Find(&list).Error
	return list, err
}

func (s *Service) GetTeam(teamID uint) (*models.Team, error) {
	var t models.Team
	if err := s.DB.Preload("Members.User").Preload("Leaves.User").First(&t, teamID).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Service) UpdateTeam(teamID uint, updates map[string]any) (*models.Team, error) {
	var t models.Team
	if err := s.DB.First(&t, teamID).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&t).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetTeam(teamID)
}

func (s *Service) RemoveTeam(teamID uint) error {
	_ = s.DB.Where("team_id = ?", teamID).Delete(&models.TeamMember{})
	_ = s.DB.Where("team_id = ?", teamID).Delete(&models.LeaveEntry{})
	return s.DB.Delete(&models.Team{}, teamID).Error
}

func (s *Service) AddTeamMember(teamID, userID uint, role models.Role, capacityHours float64, availabilityPct int) (*models.TeamMember, error) {
	if role == "" {
		role = models.RoleDeveloper
	}
	if capacityHours <= 0 {
		capacityHours = 40
	}
	if availabilityPct <= 0 {
		availabilityPct = 100
	}
	if availabilityPct > 100 {
		availabilityPct = 100
	}
	var existing models.TeamMember
	if err := s.DB.Where("team_id = ? AND user_id = ?", teamID, userID).First(&existing).Error; err == nil {
		existing.Role = role
		existing.CapacityHours = capacityHours
		existing.AvailabilityPct = availabilityPct
		if err := s.DB.Save(&existing).Error; err != nil {
			return nil, err
		}
		s.DB.Preload("User").First(&existing, existing.ID)
		return &existing, nil
	}
	m := models.TeamMember{
		TeamID: teamID, UserID: userID, Role: role,
		CapacityHours: capacityHours, AvailabilityPct: availabilityPct,
	}
	if err := s.DB.Create(&m).Error; err != nil {
		return nil, err
	}
	s.DB.Preload("User").First(&m, m.ID)
	return &m, nil
}

func (s *Service) UpdateTeamMember(memberID uint, updates map[string]any) (*models.TeamMember, error) {
	var m models.TeamMember
	if err := s.DB.First(&m, memberID).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&m).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.DB.Preload("User").First(&m, m.ID)
	return &m, nil
}

func (s *Service) RemoveTeamMember(memberID uint) error {
	return s.DB.Delete(&models.TeamMember{}, memberID).Error
}

func (s *Service) ProjectIDOfTeam(teamID uint) (uint, error) {
	var t models.Team
	if err := s.DB.Select("project_id").First(&t, teamID).Error; err != nil {
		return 0, err
	}
	if t.ProjectID == nil {
		return 0, errors.New("team is not linked to a project")
	}
	return *t.ProjectID, nil
}

func (s *Service) ProjectIDOfTeamMember(memberID uint) (uint, error) {
	var m models.TeamMember
	if err := s.DB.Select("team_id").First(&m, memberID).Error; err != nil {
		return 0, err
	}
	return s.ProjectIDOfTeam(m.TeamID)
}

func (s *Service) ProjectIDOfLeave(leaveID uint) (uint, error) {
	var l models.LeaveEntry
	if err := s.DB.Select("team_id").First(&l, leaveID).Error; err != nil {
		return 0, err
	}
	return s.ProjectIDOfTeam(l.TeamID)
}

// TeamCapacityPlan summarizes capacity vs availability and leave impact.
type TeamCapacityPlan struct {
	TeamID              uint                `json:"team_id"`
	TeamName            string              `json:"team_name"`
	TargetCapacityHours float64             `json:"target_capacity_hours"`
	TargetCapacityPts   int                 `json:"target_capacity_points"`
	GrossHours          float64             `json:"gross_hours"`
	AvailableHours      float64             `json:"available_hours"`
	LeaveHours          float64             `json:"leave_hours"`
	UtilizationPct      float64             `json:"utilization_pct"`
	Members             []CapacityMemberRow `json:"members"`
}

type CapacityMemberRow struct {
	UserID          uint    `json:"user_id"`
	Name            string  `json:"name"`
	Role            string  `json:"role"`
	CapacityHours   float64 `json:"capacity_hours"`
	AvailabilityPct int     `json:"availability_pct"`
	LeaveDays       float64 `json:"leave_days"`
	EffectiveHours  float64 `json:"effective_hours"`
}

func (s *Service) TeamCapacity(teamID uint, from, to time.Time) (*TeamCapacityPlan, error) {
	team, err := s.GetTeam(teamID)
	if err != nil {
		return nil, err
	}
	if from.IsZero() || to.IsZero() {
		from = time.Now().Truncate(24 * time.Hour)
		to = from.AddDate(0, 0, 14)
	}

	var leaves []models.LeaveEntry
	_ = s.DB.Where("team_id = ? AND start_date <= ? AND end_date >= ?", teamID, to, from).Find(&leaves)
	leaveDaysByUser := map[uint]float64{}
	for _, l := range leaves {
		start, end := l.StartDate, l.EndDate
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = to
		}
		days := end.Sub(start).Hours()/24 + 1
		if days < 0 {
			days = 0
		}
		leaveDaysByUser[l.UserID] += days
	}

	plan := &TeamCapacityPlan{
		TeamID:              team.ID,
		TeamName:            team.Name,
		TargetCapacityHours: team.CapacityHours,
		TargetCapacityPts:   team.CapacityPoints,
		Members:             []CapacityMemberRow{},
	}

	for _, m := range team.Members {
		name := "User"
		if m.User != nil {
			name = m.User.Name
		}
		leaveDays := leaveDaysByUser[m.UserID]
		leaveHours := leaveDays * 8
		effective := m.CapacityHours * float64(m.AvailabilityPct) / 100
		effective -= leaveHours
		if effective < 0 {
			effective = 0
		}
		plan.GrossHours += m.CapacityHours
		plan.AvailableHours += effective
		plan.LeaveHours += leaveHours
		plan.Members = append(plan.Members, CapacityMemberRow{
			UserID: m.UserID, Name: name, Role: string(m.Role),
			CapacityHours: m.CapacityHours, AvailabilityPct: m.AvailabilityPct,
			LeaveDays: leaveDays, EffectiveHours: round1(effective),
		})
	}
	if plan.TargetCapacityHours > 0 {
		plan.UtilizationPct = round1(plan.AvailableHours / plan.TargetCapacityHours * 100)
	}
	plan.GrossHours = round1(plan.GrossHours)
	plan.AvailableHours = round1(plan.AvailableHours)
	plan.LeaveHours = round1(plan.LeaveHours)
	return plan, nil
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

func (s *Service) AddLeave(entry *models.LeaveEntry) error {
	if entry.EndDate.Before(entry.StartDate) {
		return errors.New("end_date must be on or after start_date")
	}
	if entry.LeaveType == "" {
		entry.LeaveType = models.LeaveVacation
	}
	return s.DB.Create(entry).Error
}

func (s *Service) ListLeaves(teamID uint, from, to *time.Time) ([]models.LeaveEntry, error) {
	q := s.DB.Where("team_id = ?", teamID).Preload("User").Order("start_date asc")
	if from != nil {
		q = q.Where("end_date >= ?", *from)
	}
	if to != nil {
		q = q.Where("start_date <= ?", *to)
	}
	var list []models.LeaveEntry
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) DeleteLeave(leaveID uint) error {
	return s.DB.Delete(&models.LeaveEntry{}, leaveID).Error
}

// AvailabilityRow is a member's availability snapshot for a given day.
type AvailabilityRow struct {
	UserID          uint    `json:"user_id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Role            string  `json:"role"`
	AvailabilityPct int     `json:"availability_pct"`
	CapacityHours   float64 `json:"capacity_hours"`
	EffectiveHours  float64 `json:"effective_hours"`
	OnLeave         bool    `json:"on_leave"`
	LeaveType       string  `json:"leave_type,omitempty"`
}

func (s *Service) TeamAvailability(teamID uint, onDate time.Time) ([]AvailabilityRow, error) {
	team, err := s.GetTeam(teamID)
	if err != nil {
		return nil, err
	}
	day := onDate.Truncate(24 * time.Hour)
	var leaves []models.LeaveEntry
	_ = s.DB.Where("team_id = ? AND start_date <= ? AND end_date >= ?", teamID, day, day).Find(&leaves)
	leaveByUser := map[uint]models.LeaveEntry{}
	for _, l := range leaves {
		leaveByUser[l.UserID] = l
	}
	out := make([]AvailabilityRow, 0, len(team.Members))
	for _, m := range team.Members {
		name, email := "User", ""
		if m.User != nil {
			name, email = m.User.Name, m.User.Email
		}
		eff := m.CapacityHours * float64(m.AvailabilityPct) / 100
		row := AvailabilityRow{
			UserID: m.UserID, Name: name, Email: email, Role: string(m.Role),
			AvailabilityPct: m.AvailabilityPct, CapacityHours: m.CapacityHours,
			EffectiveHours: round1(eff),
		}
		if l, ok := leaveByUser[m.UserID]; ok {
			row.OnLeave = true
			row.LeaveType = string(l.LeaveType)
			row.EffectiveHours = 0
		}
		out = append(out, row)
	}
	return out, nil
}
