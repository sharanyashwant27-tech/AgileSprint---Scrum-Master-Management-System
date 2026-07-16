package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/agilesprint/scrum-master/internal/auth"
	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

const (
	accessTokenTTL  = 72 * time.Hour
	refreshTokenTTL = 30 * 24 * time.Hour
)

type registerReq struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	MFACode  string `json:"mfa_code"`
}

// issueTokens creates an access token + persisted refresh token for a user.
func (a *API) issueTokens(user models.User) (string, string, error) {
	access, err := auth.IssueToken(a.Secret, user.ID, user.Email, user.Name, user.SystemRole, accessTokenTTL)
	if err != nil {
		return "", "", err
	}
	rt, err := a.Svc.IssueRefreshToken(user.ID, refreshTokenTTL)
	if err != nil {
		return "", "", err
	}
	return access, rt.Token, nil
}

func (a *API) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, email and a password of at least 6 characters are required"})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash password"})
		return
	}
	verifyTok, _ := auth.RandomToken(24)
	user := models.User{
		Email: req.Email, Name: req.Name, PasswordHash: hash,
		SystemRole: models.SystemRoleMember, VerifyToken: verifyTok,
	}
	if err := a.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}
	access, refresh, err := a.issueTokens(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	c.SetCookie("token", access, int(accessTokenTTL.Seconds()), "/", "", false, true)
	c.JSON(http.StatusCreated, gin.H{
		"token":         access,
		"refresh_token": refresh,
		"user":          user,
		// In production this is emailed; exposed here to keep the demo self-contained.
		"verification_link": "/api/v1/auth/verify-email?token=" + verifyTok,
	})
}

func (a *API) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Password = strings.TrimSpace(req.Password)
	if req.Email == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}
	var user models.User
	if err := a.DB.Where("LOWER(email) = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if user.MFAEnabled {
		if req.MFACode == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "mfa code required", "mfa_required": true})
			return
		}
		if !auth.ValidateTOTP(user.MFASecret, req.MFACode) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid mfa code", "mfa_required": true})
			return
		}
	}
	if user.SystemRole == "" {
		user.SystemRole = models.SystemRoleMember
	}
	access, refresh, err := a.issueTokens(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	a.Svc.LogActivityIP(0, user.ID, models.AuditLogin, "user", user.ID,
		fmt.Sprintf("Login by %s", user.Email), c.ClientIP())
	c.SetCookie("token", access, int(accessTokenTTL.Seconds()), "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"token": access, "refresh_token": refresh, "user": user})
}

// Refresh exchanges a valid refresh token for a new access + refresh token pair.
func (a *API) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.RefreshToken == "" {
		if ck, err := c.Cookie("refresh_token"); err == nil {
			req.RefreshToken = ck
		}
	}
	if req.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token required"})
		return
	}
	user, next, err := a.Svc.ConsumeRefreshToken(req.RefreshToken, refreshTokenTTL)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	access, err := auth.IssueToken(a.Secret, user.ID, user.Email, user.Name, user.SystemRole, accessTokenTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	c.SetCookie("token", access, int(accessTokenTTL.Seconds()), "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"token": access, "refresh_token": next.Token})
}

func (a *API) Me(c *gin.Context) {
	cl := middleware.Claims(c)
	var user models.User
	if err := a.DB.First(&user, cl.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (a *API) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.RefreshToken == "" {
		if ck, err := c.Cookie("refresh_token"); err == nil {
			req.RefreshToken = ck
		}
	}
	if req.RefreshToken != "" {
		_ = a.Svc.RevokeRefreshToken(req.RefreshToken)
	}
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ChangePassword updates the caller's password after verifying the current one.
func (a *API) ChangePassword(c *gin.Context) {
	cl := middleware.Claims(c)
	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "current_password and a new password of at least 6 characters are required"})
		return
	}
	if err := a.Svc.ChangePassword(cl.UserID, req.CurrentPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "password changed"})
}

// ForgotPassword starts the reset flow. Always returns 200 to avoid leaking
// which emails are registered.
func (a *API) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid email required"})
		return
	}
	tok, _, err := a.Svc.BeginPasswordReset(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resp := gin.H{"status": "if the email exists, a reset link has been sent"}
	if tok != "" {
		// Demo convenience: real deployments email this instead.
		resp["reset_token"] = tok
	}
	c.JSON(http.StatusOK, resp)
}

// ResetPassword completes the reset flow with a valid token.
func (a *API) ResetPassword(c *gin.Context) {
	var req struct {
		Token       string `json:"token" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token and a new password of at least 6 characters are required"})
		return
	}
	if err := a.Svc.ResetPassword(req.Token, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "password reset"})
}

// VerifyEmail confirms an email address from a token link.
func (a *API) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if err := a.Svc.VerifyEmail(token); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "email verified"})
}

// ResendVerification issues a fresh verification token for the caller.
func (a *API) ResendVerification(c *gin.Context) {
	cl := middleware.Claims(c)
	tok, err := a.Svc.SetVerifyToken(cl.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":            "verification sent",
		"verification_link": "/api/v1/auth/verify-email?token=" + tok,
	})
}

// MFASetup returns a new secret + otpauth URL to be scanned by an app.
func (a *API) MFASetup(c *gin.Context) {
	cl := middleware.Claims(c)
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Persist provisionally; only marked enabled after a code is verified.
	if err := a.DB.Model(&models.User{}).Where("id = ?", cl.UserID).Update("mfa_secret", secret).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"secret":      secret,
		"otpauth_url": auth.OTPAuthURL(secret, cl.Email, "AgileSprint"),
	})
}

// MFAEnable verifies a code against the provisional secret and enables MFA.
func (a *API) MFAEnable(c *gin.Context) {
	cl := middleware.Claims(c)
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code required"})
		return
	}
	var user models.User
	if err := a.DB.First(&user, cl.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if user.MFASecret == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "run mfa setup first"})
		return
	}
	if !auth.ValidateTOTP(user.MFASecret, req.Code) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid code"})
		return
	}
	if err := a.Svc.EnableMFA(cl.UserID, user.MFASecret); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "mfa enabled"})
}

// MFADisable turns MFA off for the caller.
func (a *API) MFADisable(c *gin.Context) {
	cl := middleware.Claims(c)
	if err := a.Svc.DisableMFA(cl.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "mfa disabled"})
}

func (a *API) WS(c *gin.Context) {
	cl := middleware.Claims(c)
	if cl == nil || a.Hub == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	a.Hub.Handle(c, cl.UserID)
}
