function app() {
  return {
    token: localStorage.getItem("as_token") || "",
    refreshToken: localStorage.getItem("as_refresh") || "",
    user: null,
    email: "admin@agilesprint.dev",
    password: "admin123",
    loginBusy: false,
    showPassword: false,
    error: "",
    demoAccounts: [
      { email: "admin@agilesprint.dev", name: "Alex Admin", label: "Admin", initials: "AA", variant: "danger" },
      { email: "scrum@agilesprint.dev", name: "Sam Scrum", label: "Scrum Master", initials: "SS", variant: "warning" },
      { email: "po@agilesprint.dev", name: "Pat Owner", label: "Product Owner", initials: "PO", variant: "info" },
      { email: "dev1@agilesprint.dev", name: "Dana Dev", label: "Developer", initials: "D1", variant: "dark" },
      { email: "dev2@agilesprint.dev", name: "Drew Dev", label: "Developer", initials: "D2", variant: "secondary" },
    ],
    // Auth screen: 'login' | 'register' | 'forgot' | 'reset'
    authMode: "login",
    authMsg: "",
    mfaRequired: false,
    mfaCode: "",
    reg: { name: "", email: "", password: "" },
    forgotEmail: "",
    reset: { token: "", new_password: "" },
    account: { current_password: "", new_password: "" },
    mfa: { secret: "", otpauth_url: "", code: "" },
    logForm: { item_id: 0, hours: 1, description: "" },
    projects: [],
    projectId: Number(localStorage.getItem("as_project") || 0),
    view: "dashboard",
    report: null,
    generatedReports: null,
    reportSprintId: 0,
    reportSection: "sprint",
    reportGenerating: false,
    auditLogs: [],
    auditFilter: { action: "", from: "", to: "", actor_id: "" },
    darkMode: localStorage.getItem("as_dark") === "1",
    healthScore: null,
    aiSummary: null,
    aiRisks: null,
    aiEstimate: null,
    estimateForm: { title: "", description: "", acceptance_criteria: "", priority: "medium" },
    calendarEvents: [],
    timeline: [],
    rbacCatalog: [],
    integrations: { slack_webhook: "", teams_webhook: "", email_enabled: true, calendar_feed: true },
    dashboard: {
      activeSprint: null,
      sprintItems: [],
      progress: 0,
      pendingStories: [],
      completedStories: [],
      blockedStories: [],
      health: "No active sprint",
      healthClass: "text-bg-secondary",
      recentActivities: [],
      upcomingMeetings: [],
      velocity: [],
      burndown: [],
      burndownMeta: { remaining_work: 0, total_points: 0, completed_points: 0, sprint_name: "" },
    },
    chartSprintId: 0,
    burndownSeries: {
      points: [],
      remaining_work: 0,
      total_points: 0,
      completed_points: 0,
      sprint_name: "",
      auto_generated: true,
    },
    velocitySeries: { points: [], average: 0, sprints_in_average: 0, limit: 4 },
    backlog: [],
    board: {},
    sprints: [],
    standups: [],
    standupForm: { yesterday: "", today: "", blockers: "" },
    standupFilter: { blockersOnly: false, developer: "", date: "" },
    reviewSprintId: 0,
    reviewData: {
      completed_stories: [],
      completed_count: 0,
      accepted_count: 0,
      pending_acceptance: 0,
      review: null,
    },
    reviewForm: { summary: "", demo_notes: "", stakeholder_feedback: "" },
    retroSprintId: 0,
    retroData: { retro: null, went_well: [], didnt_go_well: [], action_items: [] },
    retroForm: {
      went_well: "",
      didnt_go_well: "",
      action_item: "",
      owner_id: "",
      due_date: "",
    },
    members: [],
    memberEmail: "",
    memberRole: "developer",
    teams: [],
    selectedTeamId: 0,
    teamTab: "teams",
    newTeam: { name: "", description: "", capacity_points: 40, capacity_hours: 160 },
    teamMemberForm: { email: "", role: "developer", capacity_hours: 40, availability_pct: 100 },
    capacityPlan: null,
    capacityRange: { from: "", to: "" },
    availability: { date: "", members: [] },
    leaves: [],
    leaveForm: { user_id: "", leave_type: "vacation", start_date: "", end_date: "", notes: "" },
    notifications: [],
    toasts: [],
    searchQuery: "",
    searchType: "all",
    searchLoading: false,
    searchData: {
      total: 0,
      results: [],
      by_type: { project: [], story: [], task: [], user: [], sprint: [], comment: [] },
    },
    searchTimer: null,
    dragId: null,
    dragOverCol: "",
    wsStatus: "Realtime: offline",
    socket: null,
    charts: {},
    columns: ["backlog", "todo", "in_progress", "code_review", "testing", "done"],
    columnLabels: {
      backlog: "Backlog",
      todo: "To Do",
      in_progress: "In Progress",
      code_review: "Code Review",
      testing: "Testing",
      done: "Done",
    },
    activeSprintId: 0,
    newItem: {
      type: "story", title: "", description: "", story_points: 3,
      priority: "medium", labels: "", acceptance_criteria: "", parent_id: null,
    },
    selectedItem: null,
    commentBody: "",
    attachmentURL: { filename: "", url: "" },
    tasks: [],
    taskFilter: { type: "task", status: "", assignee_id: "" },
    newTask: {
      type: "task", title: "", description: "", priority: "medium",
      status: "todo", assignee_id: "", estimate_hours: 0,
    },
    orgs: [],
    projectForm: {
      organization_id: 0, name: "", key: "", description: "", board_type: "scrum",
      scrum_master_email: "", product_owner_email: "",
    },
    editingProject: null,
    showArchived: false,
    roleAssign: { scrum_master_email: "", product_owner_email: "" },
    newSprint: {
      name: "", goal: "", duration_days: 14, start_date: "", end_date: "",
      capacity: 40, team_member_ids: [],
    },
    adminTab: "orgs",
    adminOrgs: [],
    adminUsers: [],
    adminOrgMembers: [],
    adminOrgId: 0,
    adminReport: null,
    adminOrg: { name: "", description: "" },
    adminUser: { name: "", email: "", password: "", system_role: "member" },
    adminTeam: { email: "", role: "developer" },
    adminSM: { project_id: 0, email: "" },
    nav: [
      { id: "dashboard", label: "Dashboard", icon: "bi-speedometer2" },
      { id: "search", label: "Search", icon: "bi-search" },
      { id: "projects", label: "Projects", icon: "bi-folder2-open" },
      { id: "backlog", label: "Product Backlog", icon: "bi-list-check" },
      { id: "board", label: "Sprint Board", icon: "bi-kanban" },
      { id: "tasks", label: "Tasks", icon: "bi-check2-square" },
      { id: "sprints", label: "Sprints", icon: "bi-flag" },
      { id: "standups", label: "Daily Standups", icon: "bi-people" },
      { id: "review", label: "Sprint Review", icon: "bi-clipboard-check" },
      { id: "retro", label: "Sprint Retrospective", icon: "bi-arrow-repeat" },
      { id: "charts", label: "Charts", icon: "bi-bar-chart-line" },
      { id: "team", label: "Team", icon: "bi-diagram-3" },
      { id: "reports", label: "Reports", icon: "bi-file-earmark-bar-graph" },
      { id: "audit", label: "Audit Logs", icon: "bi-shield-lock" },
      { id: "advanced", label: "Advanced", icon: "bi-stars" },
      { id: "notifications", label: "Notifications", icon: "bi-bell" },
      { id: "account", label: "Account", icon: "bi-person-gear" },
      { id: "admin", label: "Admin", icon: "bi-sliders" },
    ],

    isAdmin() {
      return this.user?.system_role === "admin";
    },

    // Initials for the sidebar avatar, derived from the user's name or email.
    userInitials() {
      const source = (this.user?.name || this.user?.email || "").trim();
      if (!source) return "?";
      const parts = source.split(/[\s@._-]+/).filter(Boolean);
      const first = parts[0]?.[0] || "";
      const second = parts.length > 1 ? parts[1][0] : (parts[0]?.[1] || "");
      return (first + second).toUpperCase();
    },

    // Human-friendly label for a project role code.
    roleLabel(role) {
      return {
        admin: "Administrator",
        scrum_master: "Scrum Master",
        product_owner: "Product Owner",
        developer: "Developer",
      }[role] || "";
    },

    // Role of the current user within the selected project.
    myRole() {
      if (this.isAdmin()) return "admin";
      const p = this.projects.find(p => p.id === this.projectId);
      const m = (p?.members || []).find(m => m.user_id === this.user?.id);
      return m?.role || "";
    },

    isSM() { return this.myRole() === "scrum_master" || this.isAdmin(); },
    isPO() { return this.myRole() === "product_owner" || this.isAdmin(); },
    canManageBacklog() { return this.isSM() || this.isPO(); },

    visibleNav() {
      return this.nav.filter(n => n.id !== "admin" || this.isAdmin());
    },

    async init() {
      if (this.darkMode) document.documentElement.setAttribute("data-bs-theme", "dark");
      if (!this.token) return;
      try {
        this.user = await this.api("/auth/me");
        await this.loadProjects();
        await this.refresh();
        this.connectWS();
      } catch {
        this.logout();
      }
    },

    toggleDarkMode() {
      this.darkMode = !this.darkMode;
      localStorage.setItem("as_dark", this.darkMode ? "1" : "0");
      document.documentElement.setAttribute("data-bs-theme", this.darkMode ? "dark" : "light");
    },

    async api(path, opts = {}, _retried = false) {
      const headers = { "Content-Type": "application/json", ...(opts.headers || {}) };
      // Explicit empty Authorization clears a stale token for public auth routes.
      if (Object.prototype.hasOwnProperty.call(headers, "Authorization") && headers.Authorization === "") {
        delete headers.Authorization;
      } else if (this.token) {
        headers.Authorization = `Bearer ${this.token}`;
      }
      const res = await fetch(`/api/v1${path}`, { ...opts, headers });
      const text = await res.text();
      let data = null;
      try { data = text ? JSON.parse(text) : null; } catch { data = text; }
      if (res.status === 401 && this.refreshToken && !_retried && !path.startsWith("/auth/")) {
        if (await this.doRefresh()) return this.api(path, opts, true);
      }
      if (!res.ok) throw new Error((data && data.error) || res.statusText || "request failed");
      return data;
    },

    saveSession(data) {
      this.token = data.token;
      this.user = data.user;
      localStorage.setItem("as_token", this.token);
      if (data.refresh_token) {
        this.refreshToken = data.refresh_token;
        localStorage.setItem("as_refresh", this.refreshToken);
      }
    },

    async doRefresh() {
      try {
        const res = await fetch("/api/v1/auth/refresh", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ refresh_token: this.refreshToken }),
        });
        if (!res.ok) return false;
        const data = await res.json();
        this.token = data.token;
        this.refreshToken = data.refresh_token;
        localStorage.setItem("as_token", this.token);
        localStorage.setItem("as_refresh", this.refreshToken);
        return true;
      } catch { return false; }
    },

    async useDemoAccount(acct) {
      if (this.loginBusy) return;
      this.error = "";
      this.authMsg = "";
      this.mfaRequired = false;
      this.mfaCode = "";
      // Clear any stale session before switching demo users.
      this.token = "";
      this.refreshToken = "";
      this.user = null;
      localStorage.removeItem("as_token");
      localStorage.removeItem("as_refresh");
      this.email = acct.email;
      this.password = "admin123";
      await this.login();
    },

    async login(event) {
      this.error = "";
      this.loginBusy = true;
      try {
        // Prefer live form values so browser autofill is respected.
        if (event?.target instanceof HTMLFormElement) {
          const fd = new FormData(event.target);
          const email = String(fd.get("email") || "").trim();
          const password = String(fd.get("password") || "");
          const mfa = String(fd.get("mfa_code") || "");
          if (email) this.email = email;
          if (password) this.password = password;
          if (mfa) this.mfaCode = mfa;
        }
        const body = {
          email: String(this.email || "").trim(),
          password: String(this.password || ""),
        };
        if (!body.email || !body.password) {
          throw new Error("email and password are required");
        }
        if (this.mfaRequired || this.mfaCode) body.mfa_code = this.mfaCode;

        const res = await fetch("/api/v1/auth/login", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        });
        const text = await res.text();
        let data = null;
        try { data = text ? JSON.parse(text) : null; } catch { data = null; }
        if (!res.ok) {
          const msg = (data && data.error) || res.statusText || "invalid credentials";
          if (/mfa/i.test(msg) || data?.mfa_required) this.mfaRequired = true;
          throw new Error(msg);
        }
        if (!data?.token) throw new Error("login succeeded but no token returned");

        this.mfaRequired = false;
        this.mfaCode = "";
        this.saveSession(data);
        this.view = "dashboard";
        this.error = "";

        try {
          await this.loadProjects();
          if (!this.projectId && this.projects?.[0]) {
            this.projectId = this.projects[0].id;
            this.persistProject();
          }
          await this.refresh();
          this.connectWS();
        } catch (loadErr) {
          console.warn("post-login load failed", loadErr);
          this.view = "projects";
        }
      } catch (e) {
        this.error = e.message || "invalid credentials";
      } finally {
        this.loginBusy = false;
      }
    },

    async register() {
      this.error = "";
      try {
        const data = await this.api("/auth/register", { method: "POST", body: JSON.stringify(this.reg) });
        this.saveSession(data);
        await this.loadProjects();
        await this.refresh();
        this.connectWS();
      } catch (e) { this.error = e.message; }
    },

    async forgotPassword() {
      this.error = ""; this.authMsg = "";
      try {
        const data = await this.api("/auth/forgot-password", { method: "POST", body: JSON.stringify({ email: this.forgotEmail }) });
        // Demo returns the token directly; production emails it.
        this.reset.token = data.reset_token || "";
        this.authMsg = data.reset_token
          ? "Reset token generated below — enter a new password."
          : (data.status || "If the email exists, a reset link was sent.");
        this.authMode = "reset";
      } catch (e) { this.error = e.message; }
    },

    async resetPassword() {
      this.error = ""; this.authMsg = "";
      try {
        await this.api("/auth/reset-password", { method: "POST", body: JSON.stringify(this.reset) });
        this.authMsg = "Password reset. You can sign in now.";
        this.authMode = "login";
      } catch (e) { this.error = e.message; }
    },

    async logout() {
      try { await this.api("/auth/logout", { method: "POST", body: JSON.stringify({ refresh_token: this.refreshToken }) }); } catch {}
      this.token = "";
      this.refreshToken = "";
      localStorage.removeItem("as_token");
      localStorage.removeItem("as_refresh");
      if (this.socket) this.socket.close();
      this.wsStatus = "Realtime: offline";
    },

    persistProject() {
      localStorage.setItem("as_project", String(this.projectId));
      this.connectWS();
    },

    setView(id) {
      this.view = id;
      this.refresh();
    },

    async loadProjects() {
      const q = this.showArchived ? "?include_archived=1" : "";
      this.projects = await this.api(`/projects${q}`);
      if (!this.projectId && this.projects[0]) this.projectId = this.projects[0].id;
      if (this.projectId && !this.projects.find(p => p.id === this.projectId) && this.projects[0]) {
        this.projectId = this.projects[0].id;
      }
    },

    async refresh() {
      if (this.view === "search") {
        if (this.searchQuery.trim().length >= 2) await this.runGlobalSearch();
        return;
      }
      if (!this.projectId && this.view !== "projects") return;
      if (this.view === "dashboard") await this.loadDashboard();
      if (this.view === "projects") await this.loadProjectsView();
      if (this.view === "reports") {
        this.sprints = await this.api(`/projects/${this.projectId}/sprints`);
        if (!this.reportSprintId) {
          const active = this.sprints.find(s => s.status === "active");
          this.reportSprintId = active?.id || this.sprints[0]?.id || 0;
        }
        this.report = await this.api(`/projects/${this.projectId}/report`);
      }
      if (this.view === "audit") await this.loadAuditLogs();
      if (this.view === "advanced") await this.loadAdvanced();
      if (this.view === "backlog") {
        this.backlog = await this.api(`/projects/${this.projectId}/backlog`);
        if (this.selectedItem) await this.openBacklogItem(this.selectedItem.id);
      }
      if (this.view === "board") {
        const sprints = await this.api(`/projects/${this.projectId}/sprints`);
        const active = sprints.find(s => s.status === "active");
        this.activeSprintId = active?.id || 0;
        const q = active ? `?sprint_id=${active.id}` : "";
        this.board = await this.api(`/projects/${this.projectId}/board${q}`);
      }
      if (this.view === "sprints") {
        const [sprints, members] = await Promise.all([
          this.api(`/projects/${this.projectId}/sprints`),
          this.api(`/projects/${this.projectId}/members`),
        ]);
        this.sprints = sprints;
        this.members = members;
      }
      if (this.view === "tasks") await this.loadTasks();
      if (this.view === "review") await this.loadSprintReview();
      if (this.view === "retro") await this.loadSprintRetro();
      if (this.view === "standups") {
        this.standups = await this.api(`/projects/${this.projectId}/standups`);
        const s = this.todaysStandup();
        if (s) this.loadStandupForm(s);
      }
      if (this.view === "team") await this.loadTeamModule();
      if (this.view === "notifications") this.notifications = await this.api("/notifications");
      if (this.view === "charts") await this.loadCharts();
      if (this.view === "admin") await this.loadAdmin();
    },

    queueGlobalSearch() {
      clearTimeout(this.searchTimer);
      if (this.searchQuery.trim().length < 2) {
        this.searchData = {
          total: 0,
          results: [],
          by_type: { project: [], story: [], task: [], user: [], sprint: [], comment: [] },
        };
        return;
      }
      this.searchTimer = setTimeout(() => this.runGlobalSearch(), 250);
    },

    async runGlobalSearch() {
      const q = this.searchQuery.trim();
      if (q.length < 2) return;
      this.searchLoading = true;
      try {
        this.searchData = await this.api(`/search?q=${encodeURIComponent(q)}&limit=20`);
      } finally {
        this.searchLoading = false;
      }
    },

    searchResults() {
      if (this.searchType === "all") return this.searchData.results || [];
      return this.searchData.by_type?.[this.searchType] || [];
    },

    searchTypeCount(type) {
      if (type === "all") return this.searchData.total || 0;
      return (this.searchData.by_type?.[type] || []).length;
    },

    searchTypeLabel(type) {
      return {
        project: "Project", story: "Story", task: "Task",
        user: "User", sprint: "Sprint", comment: "Comment",
      }[type] || type;
    },

    async openSearchResult(result) {
      if (result.project_id) {
        this.projectId = Number(result.project_id);
        this.persistProject();
      }
      switch (result.type) {
        case "project":
          this.setView("projects");
          break;
        case "story":
        case "comment":
          this.setView("backlog");
          await this.openBacklogItem(result.entity_id);
          break;
        case "task":
          this.setView("tasks");
          await this.openBacklogItem(result.entity_id);
          break;
        case "sprint":
          this.setView("sprints");
          break;
        case "user":
          this.setView("team");
          break;
      }
    },

    async loadProjectsView() {
      await this.loadProjects();
      try { this.orgs = await this.api("/organizations"); } catch { this.orgs = []; }
      if (!this.projectForm.organization_id && this.orgs[0]) {
        this.projectForm.organization_id = this.orgs[0].id;
      }
      if (this.projectId) {
        this.members = await this.api(`/projects/${this.projectId}/members`);
        const p = this.projects.find(x => x.id === this.projectId);
        if (p) {
          this.roleAssign.scrum_master_email = (p.members || []).find(m => m.role === "scrum_master")?.user?.email || "";
          this.roleAssign.product_owner_email = (p.members || []).find(m => m.role === "product_owner")?.user?.email || "";
        }
      }
    },

    projectSM(p) {
      return (p?.members || []).find(m => m.role === "scrum_master")?.user?.name || "—";
    },
    projectPO(p) {
      return (p?.members || []).find(m => m.role === "product_owner")?.user?.name || "—";
    },

    async createProject() {
      const orgId = this.projectForm.organization_id;
      if (!orgId) { alert("Select an organization"); return; }
      const body = {
        name: this.projectForm.name,
        key: this.projectForm.key,
        description: this.projectForm.description,
        board_type: this.projectForm.board_type,
        scrum_master_email: this.projectForm.scrum_master_email || undefined,
        product_owner_email: this.projectForm.product_owner_email || undefined,
      };
      const p = await this.api(`/organizations/${orgId}/projects`, { method: "POST", body: JSON.stringify(body) });
      this.projectForm = {
        organization_id: orgId, name: "", key: "", description: "", board_type: "scrum",
        scrum_master_email: "", product_owner_email: "",
      };
      this.projectId = p.id;
      this.persistProject();
      await this.loadProjectsView();
    },

    startEditProject(p) {
      this.editingProject = {
        id: p.id, name: p.name, description: p.description || "", board_type: p.board_type || "scrum",
      };
    },

    async saveProject() {
      if (!this.editingProject) return;
      await this.api(`/projects/${this.editingProject.id}`, {
        method: "PATCH",
        body: JSON.stringify(this.editingProject),
      });
      this.editingProject = null;
      await this.loadProjectsView();
    },

    async archiveProject(id) {
      if (!confirm("Archive this project?")) return;
      await this.api(`/projects/${id}/archive`, { method: "POST", body: "{}" });
      await this.loadProjectsView();
    },

    async unarchiveProject(id) {
      await this.api(`/projects/${id}/unarchive`, { method: "POST", body: "{}" });
      await this.loadProjectsView();
    },

    async assignProjectSM() {
      await this.api(`/projects/${this.projectId}/scrum-masters`, {
        method: "POST",
        body: JSON.stringify({ email: this.roleAssign.scrum_master_email }),
      });
      await this.loadProjectsView();
    },

    async assignProjectPO() {
      await this.api(`/projects/${this.projectId}/product-owners`, {
        method: "POST",
        body: JSON.stringify({ email: this.roleAssign.product_owner_email }),
      });
      await this.loadProjectsView();
    },

    backlogEpics() {
      return (this.backlog || []).filter(i => i.type === "epic");
    },

    // Flat backlog rows with epic → stories nesting for display.
    backlogTree() {
      const items = this.backlog || [];
      const epics = items.filter(i => i.type === "epic");
      const epicIDs = new Set(epics.map(e => e.id));
      const rows = [];
      for (const epic of epics) {
        rows.push({ item: epic, depth: 0 });
        const kids = (epic.children || []).filter(c => c.type === "story" || c.type === "bug");
        for (const kid of kids) rows.push({ item: kid, depth: 1 });
      }
      for (const i of items) {
        if (i.type === "epic") continue;
        if (i.parent_id && epicIDs.has(i.parent_id)) continue;
        rows.push({ item: i, depth: 0 });
      }
      return rows;
    },

    async createWorkItem() {
      const payload = { ...this.newItem };
      if (!payload.parent_id) delete payload.parent_id;
      await this.api(`/projects/${this.projectId}/work-items`, {
        method: "POST",
        body: JSON.stringify(payload),
      });
      this.newItem = {
        type: "story", title: "", description: "", story_points: 3,
        priority: "medium", labels: "", acceptance_criteria: "", parent_id: null,
      };
      await this.refresh();
    },

    async openBacklogItem(id) {
      this.selectedItem = await this.api(`/work-items/${id}`);
      this.commentBody = "";
    },

    async saveSelectedItem() {
      if (!this.selectedItem) return;
      const { id, title, description, priority, story_points, labels, acceptance_criteria, parent_id } = this.selectedItem;
      await this.api(`/work-items/${id}`, {
        method: "PATCH",
        body: JSON.stringify({ title, description, priority, story_points, labels, acceptance_criteria, parent_id }),
      });
      await this.refresh();
    },

    async addComment() {
      if (!this.selectedItem || !this.commentBody.trim()) return;
      await this.api(`/work-items/${this.selectedItem.id}/comments`, {
        method: "POST",
        body: JSON.stringify({ body: this.commentBody }),
      });
      this.commentBody = "";
      await this.openBacklogItem(this.selectedItem.id);
    },

    async addAttachmentURL() {
      if (!this.selectedItem) return;
      await this.api(`/work-items/${this.selectedItem.id}/attachments`, {
        method: "POST",
        body: JSON.stringify(this.attachmentURL),
      });
      this.attachmentURL = { filename: "", url: "" };
      await this.openBacklogItem(this.selectedItem.id);
    },

    async uploadAttachment(ev) {
      if (!this.selectedItem) return;
      const file = ev.target.files?.[0];
      if (!file) return;
      const fd = new FormData();
      fd.append("file", file);
      const res = await fetch(`/api/v1/work-items/${this.selectedItem.id}/attachments`, {
        method: "POST",
        headers: { Authorization: `Bearer ${this.token}` },
        body: fd,
      });
      if (!res.ok) {
        const t = await res.text();
        alert(t || "Upload failed");
        return;
      }
      ev.target.value = "";
      await this.openBacklogItem(this.selectedItem.id);
    },

    async deleteAttachment(id) {
      await this.api(`/attachments/${id}`, { method: "DELETE" });
      if (this.selectedItem) await this.openBacklogItem(this.selectedItem.id);
    },

    labelList(labels) {
      if (!labels) return [];
      return String(labels).split(",").map(s => s.trim()).filter(Boolean);
    },

    async loadTasks() {
      const [items, members] = await Promise.all([
        this.api(`/projects/${this.projectId}/work-items`),
        this.api(`/projects/${this.projectId}/members`),
      ]);
      this.members = members;
      let list = items;
      if (this.taskFilter.type) list = list.filter(i => i.type === this.taskFilter.type);
      if (this.taskFilter.status) list = list.filter(i => i.status === this.taskFilter.status);
      if (this.taskFilter.assignee_id) {
        list = list.filter(i => String(i.assignee_id || "") === String(this.taskFilter.assignee_id));
      }
      this.tasks = list;
      if (this.selectedItem) await this.openBacklogItem(this.selectedItem.id);
    },

    async createTask() {
      if (!this.newTask.title.trim()) return;
      const body = {
        type: this.newTask.type,
        title: this.newTask.title,
        description: this.newTask.description,
        priority: this.newTask.priority,
        status: this.newTask.status,
        estimate_hours: Number(this.newTask.estimate_hours) || 0,
      };
      if (this.newTask.assignee_id) body.assignee_id = Number(this.newTask.assignee_id);
      await this.api(`/projects/${this.projectId}/work-items`, {
        method: "POST",
        body: JSON.stringify(body),
      });
      this.newTask = {
        type: "task", title: "", description: "", priority: "medium",
        status: "todo", assignee_id: "", estimate_hours: 0,
      };
      await this.loadTasks();
    },

    async saveTaskDetail() {
      if (!this.selectedItem) return;
      const it = this.selectedItem;
      const body = {
        title: it.title,
        description: it.description,
        priority: it.priority,
        status: it.status,
        estimate_hours: Number(it.estimate_hours) || 0,
        assignee_id: it.assignee_id ? Number(it.assignee_id) : null,
      };
      await this.api(`/work-items/${it.id}`, { method: "PATCH", body: JSON.stringify(body) });
      await this.loadTasks();
    },

    async deleteSelectedTask() {
      if (!this.selectedItem || !this.canManageBacklog()) return;
      if (!confirm(`Delete ${this.selectedItem.key}? This cannot be undone.`)) return;
      await this.api(`/work-items/${this.selectedItem.id}`, { method: "DELETE" });
      this.selectedItem = null;
      await this.loadTasks();
    },

    async loadAuditLogs() {
      if (!this.projectId) return;
      const q = new URLSearchParams();
      if (this.auditFilter.action) q.set("action", this.auditFilter.action);
      if (this.auditFilter.from) q.set("from", this.auditFilter.from);
      if (this.auditFilter.to) q.set("to", this.auditFilter.to);
      if (this.auditFilter.actor_id) q.set("actor_id", this.auditFilter.actor_id);
      q.set("limit", "200");
      const qs = q.toString() ? `?${q}` : "";
      this.auditLogs = await this.api(`/projects/${this.projectId}/audit-logs${qs}`);
      this.members = await this.api(`/projects/${this.projectId}/members`);
    },

    auditActionLabel(action) {
      const map = {
        login: "Login",
        task_updated: "Task Update",
        story_updated: "Story Update",
        sprint_started: "Sprint Started",
        sprint_completed: "Sprint Completed",
        task_deleted: "Deleted Task",
        story_deleted: "Deleted Story",
        bug_deleted: "Deleted Bug",
        permission_change: "Permissions",
      };
      return map[action] || action;
    },

    async loadAdvanced() {
      if (!this.projectId) return;
      const [health, risks, calendar, timeline, rbac, integrations] = await Promise.all([
        this.api(`/projects/${this.projectId}/health`).catch(() => null),
        this.api(`/projects/${this.projectId}/ai/risks`).catch(() => null),
        this.api(`/projects/${this.projectId}/calendar`).catch(() => []),
        this.api(`/projects/${this.projectId}/timeline?limit=40`).catch(() => []),
        this.api(`/rbac`).catch(() => []),
        this.api(`/projects/${this.projectId}/integrations`).catch(() => ({})),
      ]);
      this.healthScore = health;
      this.aiRisks = risks;
      this.calendarEvents = calendar || [];
      this.timeline = timeline || [];
      this.rbacCatalog = rbac || [];
      this.integrations = {
        slack_webhook: integrations.slack_webhook || "",
        teams_webhook: integrations.teams_webhook || "",
        email_enabled: integrations.email_enabled !== false,
        calendar_feed: integrations.calendar_feed !== false,
      };
    },

    async generateAISummary() {
      this.aiSummary = await this.api(`/projects/${this.projectId}/ai/summary`);
    },

    async runAIEstimate() {
      if (!this.estimateForm.title.trim()) return;
      this.aiEstimate = await this.api(`/projects/${this.projectId}/ai/estimate`, {
        method: "POST",
        body: JSON.stringify(this.estimateForm),
      });
    },

    async saveIntegrations() {
      this.integrations = await this.api(`/projects/${this.projectId}/integrations`, {
        method: "PUT",
        body: JSON.stringify(this.integrations),
      });
      alert("Integrations saved");
    },

    exportFile(kind, format) {
      const url = `/api/v1/projects/${this.projectId}/export.${format}?kind=${encodeURIComponent(kind)}`;
      fetch(url, { headers: { Authorization: `Bearer ${this.token}` } })
        .then(r => r.blob())
        .then(blob => {
          const a = document.createElement("a");
          a.href = URL.createObjectURL(blob);
          a.download = `${kind}-${this.projectId}.${format}`;
          a.click();
          URL.revokeObjectURL(a.href);
        });
    },

    downloadICS() {
      fetch(`/api/v1/projects/${this.projectId}/calendar.ics`, {
        headers: { Authorization: `Bearer ${this.token}` },
      }).then(r => r.blob()).then(blob => {
        const link = document.createElement("a");
        link.href = URL.createObjectURL(blob);
        link.download = `project-${this.projectId}.ics`;
        link.click();
      });
    },

    memberName(id) {
      if (!id) return "Unassigned";
      const m = (this.members || []).find(m => m.user_id === id || m.user?.id === id);
      return m?.user?.name || "—";
    },

    actualHours(item) {
      if (typeof item?.logged_hours === "number") return item.logged_hours;
      return 0;
    },

    setSprintEndFromDuration() {
      if (!this.newSprint.start_date || !this.newSprint.duration_days) return;
      const d = new Date(this.newSprint.start_date);
      d.setDate(d.getDate() + Number(this.newSprint.duration_days));
      this.newSprint.end_date = d.toISOString().slice(0, 10);
    },

    setSprintDurationFromDates() {
      if (!this.newSprint.start_date || !this.newSprint.end_date) return;
      const start = new Date(this.newSprint.start_date);
      const end = new Date(this.newSprint.end_date);
      const days = Math.round((end - start) / 86400000);
      if (days > 0) this.newSprint.duration_days = days;
    },

    sprintMemberChecked(userID) {
      return (this.newSprint.team_member_ids || []).includes(userID);
    },

    toggleSprintMember(userID, checked) {
      const ids = new Set(this.newSprint.team_member_ids || []);
      if (checked) ids.add(userID);
      else ids.delete(userID);
      this.newSprint.team_member_ids = Array.from(ids);
    },

    async loadAdmin() {
      if (!this.isAdmin()) return;
      if (this.adminTab === "orgs" || this.adminTab === "teams") {
        this.adminOrgs = await this.api("/admin/organizations");
      }
      if (this.adminTab === "users") this.adminUsers = await this.api("/admin/users");
      if (this.adminTab === "teams" && this.adminOrgId) await this.loadOrgMembers();
      if (this.adminTab === "reports") this.adminReport = await this.api("/admin/reports");
      if (this.adminTab === "sm") await this.loadProjects();
    },

    firstName() {
      return (this.user?.name || "there").split(" ")[0];
    },

    formatDate(value) {
      if (!value) return "TBD";
      return new Date(value).toLocaleDateString(undefined, { month: "short", day: "numeric" });
    },

    daysLeft(value) {
      if (!value) return "No end date";
      const today = new Date();
      const end = new Date(value);
      const ms = end.setHours(0, 0, 0, 0) - today.setHours(0, 0, 0, 0);
      const days = Math.ceil(ms / 86400000);
      if (days < 0) return "Ended";
      if (days === 0) return "Ends today";
      return `${days} day${days === 1 ? "" : "s"} left`;
    },

    sprintHealth(progress, blockedCount, activeSprint) {
      if (!activeSprint) return { label: "No active sprint", css: "text-bg-secondary" };
      if (blockedCount > 0) return { label: "At risk - blockers", css: "text-bg-danger" };
      if (progress >= 70) return { label: "Healthy", css: "text-bg-success" };
      if (progress >= 35) return { label: "Watch", css: "text-bg-warning" };
      return { label: "Needs attention", css: "text-bg-danger" };
    },

    buildMeetings(standups, activeSprint) {
      const meetings = [];
      if (standups[0]) {
        meetings.push({
          title: "Daily Standup",
          when: this.formatDate(standups[0].date),
          note: standups[0].notes || "Team sync",
        });
      }
      if (activeSprint?.end_date) {
        meetings.push({
          title: "Sprint Review",
          when: this.formatDate(activeSprint.end_date),
          note: "Review completed work with stakeholders",
        });
        meetings.push({
          title: "Sprint Retrospective",
          when: this.formatDate(activeSprint.end_date),
          note: "Inspect and improve team process",
        });
      }
      return meetings;
    },

    async loadDashboard() {
      this.report = await this.api(`/projects/${this.projectId}/report`);
      const [sprints, velocityResp, activities, notifications, standups] = await Promise.all([
        this.api(`/projects/${this.projectId}/sprints`),
        this.api(`/projects/${this.projectId}/velocity?limit=4`),
        this.api(`/projects/${this.projectId}/activity`),
        this.api("/notifications"),
        this.api(`/projects/${this.projectId}/standups`),
      ]);
      const velocity = velocityResp.points || velocityResp || [];
      this.velocitySeries = {
        points: velocity,
        average: velocityResp.average || 0,
        sprints_in_average: velocityResp.sprints_in_average || 0,
        limit: velocityResp.limit || 4,
      };
      const active = this.report?.active_sprint || sprints.find(s => s.status === "active") || sprints[0] || null;
      let sprintItems = [];
      let burndown = [];
      let burndownMeta = { remaining_work: 0, total_points: 0, completed_points: 0, sprint_name: "" };
      let healthApi = null;
      try { healthApi = await this.api(`/projects/${this.projectId}/health`); } catch { /* optional */ }
      if (active) {
        try {
          sprintItems = await this.api(`/sprints/${active.id}/backlog`);
        } catch { sprintItems = []; }
        try {
          const series = await this.api(`/sprints/${active.id}/burndown`);
          burndown = series.points || [];
          burndownMeta = {
            remaining_work: series.remaining_work || 0,
            total_points: series.total_points || 0,
            completed_points: series.completed_points || 0,
            sprint_name: series.sprint_name || active.name,
          };
        } catch {
          burndown = [];
        }
      }
      const storyItems = sprintItems.filter(i => i.type === "story" || i.type === "bug");
      const pendingStories = storyItems.filter(i => i.status !== "done");
      const completedStories = storyItems.filter(i => i.status === "done");
      const blockedStories = storyItems.filter(i => i.blocked || String(i.labels||'').toLowerCase().includes('blocked') || i.status === 'blocked');
      const progress = healthApi?.progress_pct ?? (storyItems.length ? Math.round((completedStories.length / storyItems.length) * 100) : 0);
      const health = healthApi
        ? { label: `${healthApi.label} · ${healthApi.score}/100`, css: healthApi.css }
        : this.sprintHealth(progress, blockedStories.length, active);
      this.healthScore = healthApi;

      this.notifications = notifications;
      this.dashboard = {
        activeSprint: active,
        sprintItems,
        progress,
        pendingStories,
        completedStories,
        blockedStories,
        health: health.label,
        healthClass: health.css,
        recentActivities: activities.slice(0, 6),
        upcomingMeetings: this.buildMeetings(standups, active),
        velocity,
        burndown,
        burndownMeta,
      };
      this.renderDashboardCharts();
    },

    renderDashboardCharts() {
      this.$nextTick(() => {
        ["dashBurn", "dashVel"].forEach(k => {
          if (this.charts[k]) {
            this.charts[k].destroy();
            delete this.charts[k];
          }
        });
        const burn = document.getElementById("dashboardBurndownChart");
        const vel = document.getElementById("dashboardVelocityChart");
        if (burn && window.Chart) {
          this.charts.dashBurn = new Chart(burn, {
            type: "line",
            data: {
              labels: this.dashboard.burndown.map(p => new Date(p.date).toLocaleDateString()),
              datasets: [
                {
                  label: "Ideal Line",
                  data: this.dashboard.burndown.map(p => p.ideal_points),
                  borderColor: "#6c757d",
                  borderDash: [6, 4],
                  tension: 0.15,
                  pointRadius: 0,
                },
                {
                  label: "Actual Line",
                  data: this.dashboard.burndown.map(p => p.actual_points ?? p.remaining_points),
                  borderColor: "#0d6efd",
                  tension: 0.25,
                  spanGaps: true,
                },
                {
                  label: "Remaining Work",
                  data: this.dashboard.burndown.map(p => p.remaining_work ?? p.remaining_points),
                  borderColor: "#2563eb",
                  backgroundColor: "rgba(37,99,235,.12)",
                  fill: true,
                  tension: 0.25,
                  spanGaps: true,
                  pointRadius: 2,
                },
              ],
            },
            options: {
              responsive: true,
              maintainAspectRatio: false,
              plugins: { legend: { display: true } },
              scales: { y: { beginAtZero: true, title: { display: true, text: "Story points" } } },
            },
          });
        }
        if (vel && window.Chart) {
          const avg = this.velocitySeries.average || 0;
          this.charts.dashVel = new Chart(vel, {
            type: "bar",
            data: {
              labels: this.dashboard.velocity.map(v => v.sprint_name),
              datasets: [
                { label: "Committed", data: this.dashboard.velocity.map(v => v.committed), backgroundColor: "rgba(14,165,233,.45)" },
                { label: "Completed", data: this.dashboard.velocity.map(v => v.completed), backgroundColor: "rgba(37,99,235,.75)" },
                {
                  label: "Average",
                  data: this.dashboard.velocity.map(() => avg),
                  type: "line",
                  borderColor: "#dc3545",
                  borderDash: [6, 4],
                  pointRadius: 0,
                  tension: 0,
                },
              ],
            },
            options: {
              responsive: true,
              maintainAspectRatio: false,
              scales: { y: { beginAtZero: true, title: { display: true, text: "Story points" } } },
            },
          });
        }
      });
    },

    async adminCreateOrg() {
      await this.api("/admin/organizations", { method: "POST", body: JSON.stringify(this.adminOrg) });
      this.adminOrg = { name: "", description: "" };
      await this.loadAdmin();
    },

    async adminCreateUser() {
      await this.api("/admin/users", { method: "POST", body: JSON.stringify(this.adminUser) });
      this.adminUser = { name: "", email: "", password: "", system_role: "member" };
      await this.loadAdmin();
    },

    async loadOrgMembers() {
      if (!this.adminOrgId) { this.adminOrgMembers = []; return; }
      this.adminOrgMembers = await this.api(`/admin/organizations/${this.adminOrgId}/members`);
    },

    async adminAddOrgMember() {
      await this.api(`/organizations/${this.adminOrgId}/members`, {
        method: "POST",
        body: JSON.stringify(this.adminTeam),
      });
      this.adminTeam = { email: "", role: "developer" };
      await this.loadOrgMembers();
    },

    async adminUpdateOrgMember(m) {
      await this.api(`/admin/org-members/${m.id}`, {
        method: "PATCH",
        body: JSON.stringify({ role: m.role }),
      });
      await this.loadOrgMembers();
    },

    async adminRemoveOrgMember(id) {
      await this.api(`/admin/org-members/${id}`, { method: "DELETE" });
      await this.loadOrgMembers();
    },

    async adminAssignSM() {
      await this.api(`/admin/projects/${this.adminSM.project_id}/scrum-masters`, {
        method: "POST",
        body: JSON.stringify({ email: this.adminSM.email }),
      });
      this.adminSM = { project_id: this.adminSM.project_id, email: "" };
      alert("Scrum Master assigned");
    },

    async loadCharts() {
      Object.values(this.charts).forEach(c => { try { c.destroy(); } catch {} });
      this.charts = {};
      const sprints = await this.api(`/projects/${this.projectId}/sprints`);
      this.sprints = sprints;
      if (!this.chartSprintId) {
        const active = sprints.find(s => s.status === "active");
        this.chartSprintId = active?.id || sprints[0]?.id || 0;
      }
      const velocityResp = await this.api(`/projects/${this.projectId}/velocity?limit=4`);
      const velocity = velocityResp.points || velocityResp || [];
      this.velocitySeries = {
        points: velocity,
        average: velocityResp.average || 0,
        sprints_in_average: velocityResp.sprints_in_average || 0,
        limit: velocityResp.limit || 4,
      };
      if (this.chartSprintId) {
        this.burndownSeries = await this.api(`/sprints/${this.chartSprintId}/burndown`);
      } else {
        this.burndownSeries = {
          points: [], remaining_work: 0, total_points: 0,
          completed_points: 0, sprint_name: "", auto_generated: true,
        };
      }
      const burndown = this.burndownSeries.points || [];
      const avg = this.velocitySeries.average || 0;
      this.$nextTick(() => {
        const bc = document.getElementById("burndownChart");
        const vc = document.getElementById("velocityChart");
        if (bc && window.Chart) {
          this.charts.burn = new Chart(bc, {
            type: "line",
            data: {
              labels: burndown.map(p => new Date(p.date).toLocaleDateString()),
              datasets: [
                {
                  label: "Ideal Line",
                  data: burndown.map(p => p.ideal_points),
                  borderColor: "#6c757d",
                  borderDash: [6, 4],
                  tension: 0.15,
                  pointRadius: 0,
                },
                {
                  label: "Actual Line",
                  data: burndown.map(p => p.actual_points ?? p.remaining_points),
                  borderColor: "#0d6efd",
                  tension: 0.25,
                  spanGaps: true,
                },
                {
                  label: "Remaining Work",
                  data: burndown.map(p => p.remaining_work ?? p.remaining_points),
                  borderColor: "#2563eb",
                  backgroundColor: "rgba(37,99,235,.12)",
                  fill: true,
                  tension: 0.25,
                  spanGaps: true,
                  pointRadius: 2,
                },
              ],
            },
            options: {
              responsive: true,
              maintainAspectRatio: false,
              plugins: {
                legend: { display: true },
                title: { display: true, text: (this.burndownSeries.sprint_name || "Sprint") + " · Auto-generated" },
              },
              scales: {
                y: { beginAtZero: true, title: { display: true, text: "Story points remaining" } },
              },
            },
          });
        }
        if (vc && window.Chart) {
          this.charts.vel = new Chart(vc, {
            type: "bar",
            data: {
              labels: velocity.map(v => v.sprint_name),
              datasets: [
                { label: "Committed", data: velocity.map(v => v.committed), backgroundColor: "rgba(14,165,233,.45)" },
                { label: "Completed", data: velocity.map(v => v.completed), backgroundColor: "rgba(37,99,235,.75)" },
                {
                  label: "Average velocity",
                  data: velocity.map(() => avg),
                  type: "line",
                  borderColor: "#dc3545",
                  borderDash: [6, 4],
                  pointRadius: 0,
                  tension: 0,
                },
              ],
            },
            options: {
              responsive: true,
              maintainAspectRatio: false,
              plugins: {
                legend: { display: true },
                title: { display: true, text: "Velocity by sprint (Sprint 1–4)" },
              },
              scales: {
                x: { title: { display: true, text: "Sprint" } },
                y: { beginAtZero: true, title: { display: true, text: "Story points" } },
              },
            },
          });
        }
      });
    },

    async generateReports() {
      this.reportGenerating = true;
      this.error = "";
      try {
        const q = this.reportSprintId ? `?sprint_id=${this.reportSprintId}` : "";
        this.generatedReports = await this.api(`/projects/${this.projectId}/reports/generate${q}`);
        if (!this.reportSection) this.reportSection = "sprint";
      } catch (e) {
        this.error = e.message;
      } finally {
        this.reportGenerating = false;
      }
    },

    exportGeneratedReports() {
      if (!this.generatedReports) return;
      const blob = new Blob([JSON.stringify(this.generatedReports, null, 2)], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `agilesprint-reports-${this.projectId}-${new Date().toISOString().slice(0, 10)}.json`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    },

    async createSprint() {
      await this.api(`/projects/${this.projectId}/sprints`, {
        method: "POST",
        body: JSON.stringify(this.newSprint),
      });
      this.newSprint = {
        name: "", goal: "", duration_days: 14, start_date: "", end_date: "",
        capacity: 40, team_member_ids: [],
      };
      await this.refresh();
    },

    async startSprint(id) {
      await this.api(`/sprints/${id}/start`, { method: "POST", body: "{}" });
      await this.refresh();
    },

    async completeSprint(id) {
      if (!confirm("Complete this sprint? Unfinished items return to the backlog.")) return;
      await this.api(`/sprints/${id}/complete`, { method: "POST", body: "{}" });
      await this.refresh();
    },

    async cancelSprint(id) {
      if (!confirm("Cancel this sprint? Unfinished items return to the backlog.")) return;
      await this.api(`/sprints/${id}/cancel`, { method: "POST", body: "{}" });
      await this.refresh();
    },

    findBoardCard(id) {
      for (const col of this.columns) {
        const card = (this.board[col] || []).find(c => c.id === id);
        if (card) return { card, col };
      }
      return { card: null, col: "" };
    },

    onDragStart(ev, card) {
      // Don't start a drag from action buttons / links.
      if (ev.target.closest("button, a, input, select, textarea, label")) {
        ev.preventDefault();
        return;
      }
      this.dragId = card.id;
      this.dragOverCol = "";
      try {
        ev.dataTransfer.effectAllowed = "move";
        ev.dataTransfer.setData("text/plain", String(card.id));
        ev.dataTransfer.setData("application/x-work-item-id", String(card.id));
      } catch {}
      ev.currentTarget.classList.add("is-dragging");
      document.body.classList.add("board-dragging");
    },

    onDragEnd(ev) {
      ev.currentTarget?.classList?.remove("is-dragging");
      document.body.classList.remove("board-dragging");
      this.dragOverCol = "";
    },

    onDragOver(ev, col) {
      ev.preventDefault();
      try { ev.dataTransfer.dropEffect = "move"; } catch {}
      this.dragOverCol = col;
    },

    onDragLeave(ev, col) {
      // Only clear when leaving the column itself, not child elements.
      if (ev.currentTarget.contains(ev.relatedTarget)) return;
      if (this.dragOverCol === col) this.dragOverCol = "";
    },

    async dropCard(ev, status) {
      ev.preventDefault();
      ev.stopPropagation();
      document.body.classList.remove("board-dragging");
      this.dragOverCol = "";

      let id = this.dragId;
      try {
        const raw = ev.dataTransfer.getData("application/x-work-item-id") || ev.dataTransfer.getData("text/plain");
        if (raw) id = Number(raw) || id;
      } catch {}
      if (!id) return;

      const { card, col: fromCol } = this.findBoardCard(id);
      if (fromCol === status) {
        this.dragId = null;
        return;
      }

      // Optimistic local move for snappy UI.
      if (card && fromCol) {
        this.board[fromCol] = (this.board[fromCol] || []).filter(c => c.id !== id);
        const moved = { ...card, status, sprint_id: card.sprint_id || (status !== "backlog" ? this.activeSprintId || card.sprint_id : card.sprint_id) };
        this.board[status] = [...(this.board[status] || []), moved];
      }

      try {
        const body = { status };
        if (status !== "backlog" && this.activeSprintId && card && !card.sprint_id) {
          body.sprint_id = this.activeSprintId;
        }
        await this.api(`/work-items/${id}/status`, {
          method: "PATCH",
          body: JSON.stringify(body),
        });
      } catch (e) {
        alert(e.message || "Could not move card");
      } finally {
        this.dragId = null;
        await this.refresh();
      }
    },

    async createStandup() {
      await this.api(`/projects/${this.projectId}/standups`, {
        method: "POST",
        body: JSON.stringify({ notes: "Daily sync" }),
      });
      await this.refresh();
    },

    async loadSprintReview() {
      const sprints = await this.api(`/projects/${this.projectId}/sprints`);
      this.sprints = sprints;
      if (!this.reviewSprintId) {
        const active = sprints.find(s => s.status === "active");
        const completed = sprints.find(s => s.status === "completed");
        this.reviewSprintId = active?.id || completed?.id || sprints[0]?.id || 0;
      }
      if (!this.reviewSprintId) {
        this.reviewData = {
          completed_stories: [], completed_count: 0,
          accepted_count: 0, pending_acceptance: 0, review: null,
        };
        this.reviewForm = { summary: "", demo_notes: "", stakeholder_feedback: "" };
        return;
      }
      const data = await this.api(`/sprints/${this.reviewSprintId}/review`);
      this.reviewData = {
        completed_stories: data.completed_stories || [],
        completed_count: data.completed_count || 0,
        accepted_count: data.accepted_count || 0,
        pending_acceptance: data.pending_acceptance || 0,
        review: data.review || null,
      };
      const r = data.review || {};
      this.reviewForm = {
        summary: r.summary || "",
        demo_notes: r.demo_notes || "",
        stakeholder_feedback: r.stakeholder_feedback || "",
      };
    },

    async saveSprintReview() {
      if (!this.reviewSprintId) return;
      await this.api(`/sprints/${this.reviewSprintId}/review`, {
        method: "PUT",
        body: JSON.stringify({
          summary: this.reviewForm.summary,
          demo_notes: this.reviewForm.demo_notes,
          stakeholder_feedback: this.reviewForm.stakeholder_feedback,
        }),
      });
      await this.loadSprintReview();
    },

    async acceptReviewStory(story) {
      await this.api(`/work-items/${story.id}/accept`, {
        method: "POST",
        body: JSON.stringify({ accepted: !story.accepted }),
      });
      await this.loadSprintReview();
    },

    reviewSprint() {
      return (this.sprints || []).find(s => s.id === this.reviewSprintId) || null;
    },

    async loadSprintRetro() {
      const [sprints, members] = await Promise.all([
        this.api(`/projects/${this.projectId}/sprints`),
        this.api(`/projects/${this.projectId}/members`),
      ]);
      this.sprints = sprints;
      this.members = members;
      if (!this.retroSprintId) {
        const active = sprints.find(s => s.status === "active");
        const completed = sprints.find(s => s.status === "completed");
        this.retroSprintId = active?.id || completed?.id || sprints[0]?.id || 0;
      }
      if (!this.retroSprintId) {
        this.retroData = { retro: null, went_well: [], didnt_go_well: [], action_items: [] };
        return;
      }
      const data = await this.api(`/sprints/${this.retroSprintId}/retro`);
      this.retroData = {
        retro: data.retro || null,
        went_well: data.went_well || [],
        didnt_go_well: data.didnt_go_well || [],
        action_items: data.action_items || [],
      };
    },

    async openSprintRetro() {
      if (!this.retroSprintId) return;
      await this.api(`/sprints/${this.retroSprintId}/retro`, {
        method: "POST",
        body: JSON.stringify({ summary: "Sprint retrospective" }),
      });
      await this.loadSprintRetro();
    },

    async addRetroItem(category) {
      if (!this.retroData.retro?.id) {
        if (this.isSM()) {
          await this.openSprintRetro();
        } else {
          this.error = "Ask your Scrum Master to open the retrospective first.";
          return;
        }
      }
      const retroID = this.retroData.retro?.id;
      if (!retroID) return;

      let content = "";
      let body = { category };
      if (category === "went_well") {
        content = this.retroForm.went_well;
        body.content = content;
      } else if (category === "improve") {
        content = this.retroForm.didnt_go_well;
        body.content = content;
      } else if (category === "action_item") {
        content = this.retroForm.action_item;
        body.content = content;
        if (this.retroForm.owner_id) body.assignee_id = Number(this.retroForm.owner_id);
        if (this.retroForm.due_date) body.due_date = this.retroForm.due_date;
      }
      if (!String(content || "").trim()) return;

      await this.api(`/retros/${retroID}/items`, {
        method: "POST",
        body: JSON.stringify(body),
      });

      if (category === "went_well") this.retroForm.went_well = "";
      if (category === "improve") this.retroForm.didnt_go_well = "";
      if (category === "action_item") {
        this.retroForm.action_item = "";
        this.retroForm.owner_id = "";
        this.retroForm.due_date = "";
      }
      await this.loadSprintRetro();
    },

    async toggleRetroDone(item) {
      await this.api(`/retro-items/${item.id}`, {
        method: "PATCH",
        body: JSON.stringify({ done: !item.done }),
      });
      await this.loadSprintRetro();
    },

    async deleteRetroItem(id) {
      await this.api(`/retro-items/${id}`, { method: "DELETE" });
      await this.loadSprintRetro();
    },

    formatDueDate(d) {
      if (!d) return "—";
      return new Date(d).toLocaleDateString();
    },

    todaysStandup() {
      const today = new Date();
      today.setHours(0, 0, 0, 0);
      return (this.standups || []).find(s => {
        const d = new Date(s.date);
        d.setHours(0, 0, 0, 0);
        return d.getTime() === today.getTime();
      }) || this.standups?.[0] || null;
    },

    myStandupUpdate(standup) {
      if (!standup || !this.user) return null;
      return (standup.updates || []).find(u => u.user_id === this.user.id || u.user?.id === this.user.id) || null;
    },

    loadStandupForm(standup) {
      const mine = this.myStandupUpdate(standup);
      this.standupForm = {
        yesterday: mine?.yesterday || "",
        today: mine?.today || "",
        blockers: mine?.blockers || "",
      };
    },

    async submitStandupUpdate(standupID) {
      if (!standupID) return;
      const { yesterday, today, blockers } = this.standupForm;
      if (!String(yesterday || "").trim() && !String(today || "").trim()) {
        this.error = "Please fill in Yesterday or Today.";
        return;
      }
      this.error = "";
      await this.api(`/standups/${standupID}/updates`, {
        method: "POST",
        body: JSON.stringify({ yesterday, today, blockers }),
      });
      await this.refresh();
      const s = (this.standups || []).find(x => x.id === standupID);
      if (s) this.loadStandupForm(s);
    },

    hasBlockers(standup) {
      return (standup?.updates || []).some(u => String(u.blockers || "").trim());
    },

    // Scrum Master: flatten every update across standups for the dashboard table.
    allStandupUpdates() {
      const rows = [];
      for (const s of this.standups || []) {
        for (const u of s.updates || []) {
          rows.push({
            standup_id: s.id,
            date: s.date,
            notes: s.notes || "",
            update_id: u.id,
            user_id: u.user_id || u.user?.id,
            user_name: u.user?.name || "Developer",
            user_email: u.user?.email || "",
            yesterday: u.yesterday || "",
            today: u.today || "",
            blockers: u.blockers || "",
            has_blocker: Boolean(String(u.blockers || "").trim()),
          });
        }
      }
      return rows;
    },

    filteredStandupUpdates() {
      let rows = this.allStandupUpdates();
      if (this.standupFilter.blockersOnly) {
        rows = rows.filter(r => r.has_blocker);
      }
      if (this.standupFilter.developer) {
        const id = String(this.standupFilter.developer);
        rows = rows.filter(r => String(r.user_id) === id);
      }
      if (this.standupFilter.date) {
        const want = this.standupFilter.date;
        rows = rows.filter(r => {
          const d = new Date(r.date);
          const iso = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
          return iso === want;
        });
      }
      return rows;
    },

    standupDeveloperOptions() {
      const map = new Map();
      for (const r of this.allStandupUpdates()) {
        if (r.user_id && !map.has(r.user_id)) {
          map.set(r.user_id, r.user_name);
        }
      }
      return [...map.entries()].map(([id, name]) => ({ id, name }));
    },

    standupBlockerCount() {
      return this.allStandupUpdates().filter(r => r.has_blocker).length;
    },

    csvEscape(val) {
      const s = String(val ?? "");
      if (/[",\n\r]/.test(s)) return `"${s.replace(/"/g, '""')}"`;
      return s;
    },

    exportStandupReport() {
      const rows = this.filteredStandupUpdates();
      const header = ["Date", "Developer", "Email", "Yesterday", "Today", "Blockers", "Has Blocker"];
      const lines = [header.join(",")];
      for (const r of rows) {
        const d = new Date(r.date);
        const dateStr = d.toLocaleDateString();
        lines.push([
          this.csvEscape(dateStr),
          this.csvEscape(r.user_name),
          this.csvEscape(r.user_email),
          this.csvEscape(r.yesterday),
          this.csvEscape(r.today),
          this.csvEscape(r.blockers),
          r.has_blocker ? "Yes" : "No",
        ].join(","));
      }
      const blob = new Blob([lines.join("\n")], { type: "text/csv;charset=utf-8" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      const stamp = new Date().toISOString().slice(0, 10);
      a.href = url;
      a.download = `standup-report-${this.projectId}-${stamp}.csv`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    },

    async loadTeamModule() {
      const [members, teams] = await Promise.all([
        this.api(`/projects/${this.projectId}/members`),
        this.api(`/projects/${this.projectId}/teams`),
      ]);
      this.members = members;
      this.teams = teams;
      if (!this.selectedTeamId && teams[0]) this.selectedTeamId = teams[0].id;
      if (this.selectedTeamId && !teams.find(t => t.id === this.selectedTeamId)) {
        this.selectedTeamId = teams[0]?.id || 0;
      }
      if (!this.capacityRange.from) {
        const d = new Date();
        this.capacityRange.from = d.toISOString().slice(0, 10);
        const end = new Date(d); end.setDate(end.getDate() + 14);
        this.capacityRange.to = end.toISOString().slice(0, 10);
      }
      if (!this.availability.date) {
        this.availability.date = new Date().toISOString().slice(0, 10);
      }
      if (this.selectedTeamId) {
        await this.refreshSelectedTeam();
      } else {
        this.capacityPlan = null;
        this.availability = { ...this.availability, members: [] };
        this.leaves = [];
      }
    },

    selectedTeam() {
      return (this.teams || []).find(t => t.id === this.selectedTeamId) || null;
    },

    async refreshSelectedTeam() {
      if (!this.selectedTeamId) return;
      const team = await this.api(`/teams/${this.selectedTeamId}`);
      const idx = this.teams.findIndex(t => t.id === team.id);
      if (idx >= 0) this.teams[idx] = team; else this.teams.push(team);

      const from = this.capacityRange.from, to = this.capacityRange.to;
      this.capacityPlan = await this.api(`/teams/${this.selectedTeamId}/capacity?from=${from}&to=${to}`);
      const avail = await this.api(`/teams/${this.selectedTeamId}/availability?date=${this.availability.date}`);
      this.availability = { date: avail.date || this.availability.date, members: avail.members || [] };
      this.leaves = await this.api(`/teams/${this.selectedTeamId}/leaves?from=${from}&to=${to}`);
    },

    async createTeam() {
      if (!this.newTeam.name.trim()) return;
      const t = await this.api(`/projects/${this.projectId}/teams`, {
        method: "POST",
        body: JSON.stringify(this.newTeam),
      });
      this.newTeam = { name: "", description: "", capacity_points: 40, capacity_hours: 160 };
      this.selectedTeamId = t.id;
      await this.loadTeamModule();
    },

    async saveTeamSettings() {
      const t = this.selectedTeam();
      if (!t) return;
      await this.api(`/teams/${t.id}`, {
        method: "PATCH",
        body: JSON.stringify({
          name: t.name,
          description: t.description,
          capacity_points: Number(t.capacity_points) || 0,
          capacity_hours: Number(t.capacity_hours) || 0,
        }),
      });
      await this.loadTeamModule();
    },

    async deleteTeam(id) {
      if (!confirm("Delete this team?")) return;
      await this.api(`/teams/${id}`, { method: "DELETE" });
      this.selectedTeamId = 0;
      await this.loadTeamModule();
    },

    async assignTeamMember() {
      if (!this.selectedTeamId || !this.teamMemberForm.email.trim()) return;
      await this.api(`/teams/${this.selectedTeamId}/members`, {
        method: "POST",
        body: JSON.stringify({
          email: this.teamMemberForm.email,
          role: this.teamMemberForm.role,
          capacity_hours: Number(this.teamMemberForm.capacity_hours) || 40,
          availability_pct: Number(this.teamMemberForm.availability_pct) || 100,
        }),
      });
      this.teamMemberForm = { email: "", role: "developer", capacity_hours: 40, availability_pct: 100 };
      await this.loadTeamModule();
    },

    async updateTeamMemberRow(m) {
      await this.api(`/team-members/${m.id}`, {
        method: "PATCH",
        body: JSON.stringify({
          capacity_hours: Number(m.capacity_hours) || 0,
          availability_pct: Number(m.availability_pct) || 0,
          role: m.role,
        }),
      });
      await this.refreshSelectedTeam();
    },

    async removeTeamMember(id) {
      await this.api(`/team-members/${id}`, { method: "DELETE" });
      await this.loadTeamModule();
    },

    async addLeaveEntry() {
      if (!this.selectedTeamId || !this.leaveForm.user_id || !this.leaveForm.start_date || !this.leaveForm.end_date) return;
      await this.api(`/teams/${this.selectedTeamId}/leaves`, {
        method: "POST",
        body: JSON.stringify({
          user_id: Number(this.leaveForm.user_id),
          leave_type: this.leaveForm.leave_type,
          start_date: this.leaveForm.start_date,
          end_date: this.leaveForm.end_date,
          notes: this.leaveForm.notes,
        }),
      });
      this.leaveForm = { user_id: "", leave_type: "vacation", start_date: "", end_date: "", notes: "" };
      await this.refreshSelectedTeam();
    },

    async deleteLeaveEntry(id) {
      await this.api(`/leaves/${id}`, { method: "DELETE" });
      await this.refreshSelectedTeam();
    },

    async addMember() {
      await this.api(`/projects/${this.projectId}/members`, {
        method: "POST",
        body: JSON.stringify({ email: this.memberEmail, role: this.memberRole }),
      });
      this.memberEmail = "";
      await this.refresh();
    },

    async readAll() {
      await this.api("/notifications/read-all", { method: "POST", body: "{}" });
      await this.refresh();
    },

    unreadCount() {
      return (this.notifications || []).filter(n => !n.read_at).length;
    },

    notifKindLabel(kind) {
      const map = {
        sprint_started: "Sprint Started",
        task_assigned: "Task Assigned",
        story_completed: "Story Completed",
        comment_added: "Comment Added",
        bug_created: "Bug Created",
        general: "General",
      };
      return map[kind] || kind || "Notification";
    },

    pushToast(n) {
      const toast = {
        id: n.id || Date.now(),
        kind: n.kind,
        title: n.title,
        message: n.message,
      };
      this.toasts = [toast, ...this.toasts].slice(0, 5);
      setTimeout(() => {
        this.toasts = this.toasts.filter(t => t.id !== toast.id);
      }, 6000);
    },

    async markRead(n) {
      if (!n?.id || n.read_at) return;
      await this.api(`/notifications/${n.id}/read`, { method: "POST", body: "{}" });
      n.read_at = new Date().toISOString();
    },

    openNotification(n) {
      this.markRead(n);
      if (n.link && n.link.includes("board")) this.setView("board");
      else if (n.link && n.link.includes("backlog")) this.setView("backlog");
      else this.setView("notifications");
    },

    // --- Account & security ---
    async changePassword() {
      this.authMsg = ""; this.error = "";
      try {
        await this.api("/auth/change-password", { method: "POST", body: JSON.stringify(this.account) });
        this.account = { current_password: "", new_password: "" };
        this.authMsg = "Password changed.";
      } catch (e) { this.error = e.message; }
    },

    async resendVerification() {
      try {
        const data = await this.api("/auth/verify-email/resend", { method: "POST", body: "{}" });
        // Demo convenience: open the verification link directly.
        if (data.verification_link) { await fetch(data.verification_link); this.user = await this.api("/auth/me"); }
        this.authMsg = "Email verified.";
      } catch (e) { this.error = e.message; }
    },

    async mfaSetup() {
      this.error = "";
      try {
        const data = await this.api("/auth/mfa/setup", { method: "POST", body: "{}" });
        this.mfa.secret = data.secret;
        this.mfa.otpauth_url = data.otpauth_url;
      } catch (e) { this.error = e.message; }
    },

    async mfaEnable() {
      this.error = "";
      try {
        await this.api("/auth/mfa/enable", { method: "POST", body: JSON.stringify({ code: this.mfa.code }) });
        this.user = await this.api("/auth/me");
        this.mfa = { secret: "", otpauth_url: "", code: "" };
        this.authMsg = "MFA enabled.";
      } catch (e) { this.error = e.message; }
    },

    async mfaDisable() {
      this.error = "";
      try {
        await this.api("/auth/mfa/disable", { method: "POST", body: "{}" });
        this.user = await this.api("/auth/me");
        this.authMsg = "MFA disabled.";
      } catch (e) { this.error = e.message; }
    },

    // --- Role-based work item actions ---
    async assignItem(card) {
      const email = prompt("Assign to (user email, blank to unassign):", card.assignee?.email || "");
      if (email === null) return;
      let assignee_id = null;
      if (email.trim()) {
        const users = await this.api(`/users?q=${encodeURIComponent(email.trim())}`);
        const u = (users || []).find(u => u.email === email.trim()) || (users || [])[0];
        if (!u) { alert("User not found"); return; }
        assignee_id = u.id;
      }
      await this.api(`/work-items/${card.id}/assign`, { method: "POST", body: JSON.stringify({ assignee_id }) });
      await this.refresh();
    },

    async acceptItem(card) {
      await this.api(`/work-items/${card.id}/accept`, { method: "POST", body: JSON.stringify({ accepted: !card.accepted }) });
      await this.refresh();
    },

    async completeItem(card) {
      await this.api(`/work-items/${card.id}/complete`, { method: "POST", body: "{}" });
      await this.refresh();
    },

    openLogWork(card) {
      this.logForm = { item_id: card.id, hours: 1, description: "" };
    },

    async submitLogWork() {
      await this.api(`/work-items/${this.logForm.item_id}/worklogs`, {
        method: "POST",
        body: JSON.stringify({ hours: Number(this.logForm.hours), description: this.logForm.description }),
      });
      this.logForm = { item_id: 0, hours: 1, description: "" };
      await this.refresh();
    },

    async saveSprintGoal(s) {
      const goal = prompt("Sprint goal:", s.goal || "");
      if (goal === null) return;
      await this.api(`/sprints/${s.id}/goal`, { method: "PATCH", body: JSON.stringify({ goal }) });
      await this.refresh();
    },

    connectWS() {
      if (!this.token || !this.projectId) return;
      if (this.socket) this.socket.close();
      const proto = location.protocol === "https:" ? "wss" : "ws";
      const url = `${proto}://${location.host}/api/v1/ws?project_id=${this.projectId}&token=${encodeURIComponent(this.token)}`;
      this.socket = new WebSocket(url);
      this.socket.onopen = () => { this.wsStatus = "Realtime: connected"; };
      this.socket.onclose = () => { this.wsStatus = "Realtime: offline"; };
      this.socket.onerror = () => { this.wsStatus = "Realtime: reconnecting..."; };
      this.socket.onmessage = (ev) => {
        let data = null;
        try { data = JSON.parse(ev.data); } catch { data = null; }
        if (data?.type === "notification" && data.payload) {
          const n = data.payload;
          this.notifications = [n, ...(this.notifications || []).filter(x => x.id !== n.id)];
          this.pushToast(n);
          return;
        }
        this.refresh();
      };
    },
  };
}

// Expose for Alpine x-data="app()"
window.app = app;
