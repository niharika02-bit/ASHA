package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/project-asha/api/internal/config"
	"github.com/project-asha/api/internal/models"
	"github.com/project-asha/api/internal/repository"
	"github.com/project-asha/api/internal/service"
)

type Server struct {
	Config config.Config
	Store  repository.Store
	App    *service.App
	AI     *service.AIClient
	Media  *service.MediaStore
}

type apiError struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

type identity struct {
	Role   string
	UserID string
}

var validRoles = map[string]bool{"Citizen": true, "Family": true, "Police": true, "NGO": true, "Hospital": true}

func (s Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), s.cors(), s.requestIDMiddleware(), s.identityMiddleware())
	r.GET("/health", s.health)
	r.GET("/ready", s.ready)
	v1 := r.Group("/api/v1")
	v1.GET("/meta", s.meta)
	v1.POST("/media", s.requireRoles("Citizen", "Family", "Police", "NGO", "Hospital"), s.uploadMedia)
	v1.POST("/media/:id/quality", s.requireRoles("Citizen", "Family", "Police", "NGO", "Hospital"), s.mediaQuality)

	v1.GET("/dashboard/summary", s.requireRoles("Police", "NGO"), s.dashboardSummary)
	v1.GET("/analytics/summary", s.requireRoles("Police", "NGO"), s.analyticsSummary)

	v1.GET("/cases", s.listCases)
	v1.POST("/cases", s.requireRoles("Family", "Police", "NGO"), s.createCase)
	v1.GET("/cases/:id", s.getCase)
	v1.PATCH("/cases/:id/status", s.requireRoles("Police"), s.updateCaseStatus)
	v1.GET("/cases/:id/timeline", s.requireRoles("Family", "Police", "NGO"), s.caseTimeline)
	v1.GET("/cases/:id/consent", s.requireRoles("Family", "Police"), s.getConsent)
	v1.PUT("/cases/:id/consent", s.requireRoles("Family", "Police"), s.putConsent)

	v1.GET("/sightings", s.requireRoles("Police", "NGO"), s.listSightings)
	v1.GET("/sightings/:id", s.requireRoles("Police", "NGO"), s.getSighting)
	v1.POST("/sightings", s.requireRoles("Citizen", "Family", "Police", "NGO"), s.createSighting)
	v1.POST("/sightings/:id/verify", s.requireRoles("Police"), s.verifySighting)

	v1.GET("/matches", s.requireRoles("Police"), s.listMatches)
	v1.GET("/matches/:id", s.requireRoles("Police"), s.getMatch)
	v1.POST("/matches/:id/review", s.requireRoles("Police"), s.reviewMatch)

	v1.GET("/organizations", s.listOrganizations)
	v1.GET("/volunteer-tasks", s.requireRoles("Citizen", "Police", "NGO"), s.listVolunteerTasks)
	v1.PATCH("/volunteer-tasks/:id", s.requireRoles("Police", "NGO"), s.updateVolunteerTask)
	v1.GET("/activities", s.requireRoles("Police", "NGO"), s.listActivities)
	v1.GET("/notifications", s.listNotifications)
	v1.PATCH("/notifications/read-all", s.markNotificationsRead)
	v1.GET("/family/cases/:id/updates", s.requireRoles("Family", "Police"), s.familyUpdates)
	v1.GET("/audit", s.requireRoles("Police"), s.listAudit)

	v1.GET("/demo/state", s.requireDemo, s.demoState)
	v1.POST("/demo/advance", s.requireDemo, s.advanceDemo)
	v1.POST("/demo/reset", s.requireDemo, s.resetDemo)
	return r
}

func (s Server) requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if id == "" {
			id = "req-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		}
		c.Set("requestID", id)
		c.Header("X-Request-ID", id)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

func (s Server) cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" || origin == s.Config.AllowedOrigin {
			c.Header("Access-Control-Allow-Origin", s.Config.AllowedOrigin)
		}
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Asha-Role, X-Asha-User, X-Request-ID")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, OPTIONS")
		c.Header("Access-Control-Expose-Headers", "X-Request-ID")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (s Server) identityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := strings.TrimSpace(c.GetHeader("X-Asha-Role"))
		if role == "" && s.Config.DemoMode {
			role = "Police"
		}
		if !validRoles[role] {
			role = "Citizen"
		}
		user := strings.TrimSpace(c.GetHeader("X-Asha-User"))
		if user == "" {
			user = defaultUser(role)
		}
		c.Set("identity", identity{Role: role, UserID: user})
		c.Next()
	}
}
func defaultUser(role string) string {
	switch role {
	case "Police":
		return "aarav-sharma"
	case "Family":
		return "mehra-family"
	case "NGO":
		return "sahaay-coordinator"
	case "Hospital":
		return "lnjp-partner-desk"
	default:
		return "citizen-demo"
	}
}
func ident(c *gin.Context) identity {
	v, _ := c.Get("identity")
	if id, ok := v.(identity); ok {
		return id
	}
	return identity{Role: "Citizen", UserID: "citizen-demo"}
}

func (s Server) canReadCase(c *gin.Context, v models.Case, id identity) bool {
	switch id.Role {
	case "Police", "NGO":
		return true
	case "Family":
		return v.OwnerUserID != "" && v.OwnerUserID == id.UserID
	case "Citizen":
		consent, err := s.Store.GetConsent(c, v.ID)
		return err == nil && consent.PublicProfile && (v.Status == "verified" || v.Status == "active-search")
	case "Hospital":
		consent, err := s.Store.GetConsent(c, v.ID)
		return err == nil && consent.PartnerSharing && (v.Status == "verified" || v.Status == "active-search")
	default:
		return false
	}
}

func (s Server) requireCaseOwnerForFamily(c *gin.Context, caseID string) bool {
	id := ident(c)
	if id.Role != "Family" {
		return true
	}
	v, err := s.Store.GetCase(c, caseID)
	if err != nil || v.OwnerUserID == "" || v.OwnerUserID != id.UserID {
		c.JSON(http.StatusForbidden, apiError{Error: "family access is limited to cases registered to this account", Code: "family_case_forbidden"})
		return false
	}
	return true
}

func (s Server) requireRoles(roles ...string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		id := ident(c)
		if !allowed[id.Role] {
			c.AbortWithStatusJSON(http.StatusForbidden, apiError{Error: "this role cannot access the requested operational data", Code: "role_forbidden"})
			return
		}
		c.Next()
	}
}
func (s Server) requireDemo(c *gin.Context) {
	if !s.Config.DemoMode {
		c.AbortWithStatusJSON(http.StatusNotFound, apiError{Error: "demo controls are disabled", Code: "demo_disabled"})
		return
	}
	id := ident(c)
	if id.Role != "Police" && id.Role != "NGO" {
		c.AbortWithStatusJSON(http.StatusForbidden, apiError{Error: "demo mutation controls are limited to responder roles", Code: "role_forbidden"})
		return
	}
	c.Next()
}

func (s Server) meta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":                      "Project Asha Operational API",
		"version":                   "0.4.0",
		"demoMode":                  s.Config.DemoMode,
		"storage":                   s.Store.Mode(),
		"identityMode":              "hackathon-header-rbac",
		"aiMode":                    "decision-support-only",
		"humanVerificationRequired": true,
	})
}

func (s Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, models.HealthStatus{Status: "ok", Service: "asha-api", Mode: s.Store.Mode(), Database: "unchecked", AIService: "unchecked", Version: "0.4.0"})
}
func (s Server) ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	db := "memory"
	if s.Store.Mode() == "postgres" {
		db = "ok"
		if err := s.Store.Ping(ctx); err != nil {
			db = "unavailable"
		}
	}
	ai := "ok"
	if err := s.AI.Health(ctx); err != nil {
		ai = "degraded-fallback"
	}
	status := http.StatusOK
	state := "ready"
	if db == "unavailable" {
		status = http.StatusServiceUnavailable
		state = "not-ready"
	}
	c.JSON(status, models.HealthStatus{Status: state, Service: "asha-api", Mode: s.Store.Mode(), Database: db, AIService: ai, Version: "0.4.0"})
}

func (s Server) uploadMedia(c *gin.Context) {
	if s.Media == nil {
		c.JSON(http.StatusServiceUnavailable, apiError{Error: "media storage is unavailable", Code: "media_unavailable"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, s.Media.MaxBytes+1024*1024)
	purpose := strings.TrimSpace(c.PostForm("purpose"))
	if purpose != "sighting" && purpose != "reference" {
		c.JSON(http.StatusBadRequest, apiError{Error: "purpose must be sighting or reference", Code: "invalid_media_purpose"})
		return
	}
	if ident(c).Role == "Citizen" && purpose == "reference" {
		c.JSON(http.StatusForbidden, apiError{Error: "citizen uploads are limited to sighting media", Code: "media_purpose_forbidden"})
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, apiError{Error: "an image file is required", Code: "missing_media"})
		return
	}
	defer file.Close()
	asset, err := s.Media.Save(file, header, purpose)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrMediaTooLarge):
			c.JSON(http.StatusRequestEntityTooLarge, apiError{Error: err.Error(), Code: "media_too_large"})
		case errors.Is(err, service.ErrUnsupportedMedia):
			c.JSON(http.StatusUnsupportedMediaType, apiError{Error: "only JPEG, PNG and WebP images are accepted", Code: "unsupported_media"})
		default:
			c.JSON(http.StatusBadRequest, apiError{Error: "could not store image", Code: "media_store_failed"})
		}
		return
	}
	id := ident(c)
	_ = s.Store.CreateAudit(c, models.AuditEvent{ID: "A-" + strconv.FormatInt(time.Now().UnixNano(), 10), ActorID: id.UserID, ActorRole: id.Role, Action: "media.upload", Entity: "media_asset", EntityID: asset.AssetID, Detail: "Private image uploaded for " + purpose + " workflow", CreatedAt: time.Now()})
	c.JSON(http.StatusCreated, asset)
}

func (s Server) mediaQuality(c *gin.Context) {
	if s.Media == nil || !s.Media.Exists(c.Param("id")) {
		c.JSON(http.StatusNotFound, apiError{Error: "media asset not found", Code: "media_not_found"})
		return
	}
	quality, err := s.AI.Quality(c, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, apiError{Error: "AI quality service unavailable; sighting submission can still use the backend fallback", Code: "ai_quality_degraded"})
		return
	}
	c.JSON(http.StatusOK, quality)
}

func (s Server) dashboardSummary(c *gin.Context) {
	v, err := s.Store.DashboardSummary(c)
	if err != nil {
		serverError(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 700*time.Millisecond)
	defer cancel()
	v.AIServiceConnected = s.AI.Health(ctx) == nil
	v.DatabaseConnected = s.Store.Ping(ctx) == nil
	c.JSON(http.StatusOK, v)
}
func (s Server) analyticsSummary(c *gin.Context) {
	v, err := s.Store.AnalyticsSummary(c)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s Server) listCases(c *gin.Context) {
	list, err := s.Store.ListCases(c)
	if err != nil {
		serverError(c, err)
		return
	}
	id := ident(c)
	filtered := make([]models.Case, 0, len(list))
	for _, item := range list {
		switch id.Role {
		case "Family":
			if item.OwnerUserID != id.UserID {
				continue
			}
		case "Citizen":
			consent, err := s.Store.GetConsent(c, item.ID)
			if err != nil || !consent.PublicProfile || (item.Status != "verified" && item.Status != "active-search") {
				continue
			}
		case "Hospital":
			consent, err := s.Store.GetConsent(c, item.ID)
			if err != nil || !consent.PartnerSharing || (item.Status != "verified" && item.Status != "active-search") {
				continue
			}
		}
		filtered = append(filtered, service.RedactCase(item, id.Role))
	}
	c.JSON(http.StatusOK, filtered)
}
func (s Server) getCase(c *gin.Context) {
	v, err := s.Store.GetCase(c, c.Param("id"))
	if err != nil {
		storeError(c, err, "case")
		return
	}
	id := ident(c)
	if !s.canReadCase(c, v, id) {
		c.JSON(http.StatusForbidden, apiError{Error: "this identity cannot access the requested case", Code: "case_forbidden"})
		return
	}
	c.JSON(http.StatusOK, service.RedactCase(v, id.Role))
}
func (s Server) createCase(c *gin.Context) {
	var in models.CreateCaseRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "invalid case payload", err)
		return
	}
	if s.Media != nil {
		for _, assetID := range in.ReferenceAssetIDs {
			asset, err := s.Media.Metadata(assetID)
			if err != nil || asset.Purpose != "reference" {
				c.JSON(http.StatusBadRequest, apiError{Error: "reference image asset is missing or has the wrong upload purpose", Code: "invalid_media_asset"})
				return
			}
		}
	}
	id := ident(c)
	v, err := s.App.CreateCase(c, in, id.UserID, id.Role)
	if err != nil {
		badRequest(c, "could not create case", err)
		return
	}
	c.JSON(http.StatusCreated, service.RedactCase(v, id.Role))
}
func (s Server) updateCaseStatus(c *gin.Context) {
	var in struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "status is required", err)
		return
	}
	id := ident(c)
	v, err := s.App.SetCaseStatus(c, c.Param("id"), in.Status, id.UserID, id.Role)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			storeError(c, err, "case")
			return
		}
		if errors.Is(err, service.ErrInvalidCaseTransition) {
			c.JSON(http.StatusConflict, apiError{Error: err.Error(), Code: "invalid_case_transition"})
			return
		}
		badRequest(c, "invalid case status", err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) caseTimeline(c *gin.Context) {
	if !s.requireCaseOwnerForFamily(c, c.Param("id")) {
		return
	}
	list, err := s.Store.ListTimeline(c, c.Param("id"))
	if err != nil {
		serverError(c, err)
		return
	}
	role := ident(c).Role
	if role != "Police" && role != "NGO" {
		filtered := list[:0]
		for _, e := range list {
			if e.Visibility == "family" {
				filtered = append(filtered, e)
			}
		}
		list = filtered
	}
	c.JSON(http.StatusOK, list)
}

func (s Server) getConsent(c *gin.Context) {
	if !s.requireCaseOwnerForFamily(c, c.Param("id")) {
		return
	}
	v, err := s.Store.GetConsent(c, c.Param("id"))
	if err != nil {
		storeError(c, err, "consent record")
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) putConsent(c *gin.Context) {
	if !s.requireCaseOwnerForFamily(c, c.Param("id")) {
		return
	}
	var in models.ConsentRecord
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "invalid consent payload", err)
		return
	}
	in.CaseID = c.Param("id")
	id := ident(c)
	v, err := s.App.SetConsent(c, in, id.UserID, id.Role)
	if err != nil {
		storeError(c, err, "consent record")
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s Server) listSightings(c *gin.Context) {
	list, err := s.Store.ListSightings(c, c.Query("caseId"))
	if err != nil {
		serverError(c, err)
		return
	}
	role := ident(c).Role
	for i := range list {
		list[i] = service.RedactSighting(list[i], role)
	}
	c.JSON(http.StatusOK, list)
}
func (s Server) getSighting(c *gin.Context) {
	v, err := s.Store.GetSighting(c, c.Param("id"))
	if err != nil {
		storeError(c, err, "sighting")
		return
	}
	c.JSON(http.StatusOK, service.RedactSighting(v, ident(c).Role))
}
func (s Server) createSighting(c *gin.Context) {
	var in models.CreateSightingRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "invalid sighting payload", err)
		return
	}
	if ident(c).Role == "Citizen" && in.CaseID != nil {
		caseRecord, caseErr := s.Store.GetCase(c, *in.CaseID)
		consent, consentErr := s.Store.GetConsent(c, *in.CaseID)
		if caseErr != nil || consentErr != nil || !consent.PublicProfile || (caseRecord.Status != "verified" && caseRecord.Status != "active-search") {
			c.JSON(http.StatusForbidden, apiError{Error: "citizen sightings may only target a public verified/active alert or be submitted without a case reference", Code: "case_not_public"})
			return
		}
	}
	if s.Media != nil {
		asset, err := s.Media.Metadata(in.AssetID)
		if in.AssetID == "" || err != nil || asset.Purpose != "sighting" {
			c.JSON(http.StatusBadRequest, apiError{Error: "upload a sighting-purpose image before submitting the report", Code: "invalid_media_asset"})
			return
		}
	}
	id := ident(c)
	v, match, err := s.App.CreateSighting(c, in, id.UserID, id.Role)
	if err != nil {
		badRequest(c, "could not submit sighting", err)
		return
	}
	response := gin.H{"sighting": service.RedactSighting(v, id.Role), "message": "Sighting securely submitted for authorized review."}
	if id.Role == "Police" {
		response["candidateGenerated"] = match != nil
		if match != nil {
			response["candidate"] = match
		}
	}
	c.JSON(http.StatusCreated, response)
}

func (s Server) verifySighting(c *gin.Context) {
	id := ident(c)
	v, err := s.App.VerifySighting(c, c.Param("id"), id.UserID, id.Role)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			storeError(c, err, "sighting")
			return
		}
		badRequest(c, "could not verify sighting", err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s Server) listMatches(c *gin.Context) {
	list, err := s.Store.ListMatches(c)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
func (s Server) getMatch(c *gin.Context) {
	v, err := s.Store.GetMatch(c, c.Param("id"))
	if err != nil {
		storeError(c, err, "match")
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) reviewMatch(c *gin.Context) {
	var in models.ReviewDecision
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "review state must be plausible or rejected", err)
		return
	}
	id := ident(c)
	v, err := s.App.ReviewMatch(c, c.Param("id"), in.State, in.Note, id.UserID, id.Role)
	if err != nil {
		if errors.Is(err, service.ErrMatchAlreadyReviewed) {
			c.JSON(http.StatusConflict, apiError{Error: err.Error(), Code: "match_already_reviewed"})
			return
		}
		storeError(c, err, "match")
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s Server) listOrganizations(c *gin.Context) {
	v, err := s.Store.ListOrganizations(c)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) listVolunteerTasks(c *gin.Context) {
	v, err := s.Store.ListVolunteerTasks(c)
	if err != nil {
		serverError(c, err)
		return
	}
	if ident(c).Role == "Citizen" {
		for i := range v {
			if v[i].Status == "restricted" {
				v[i].Team = "Responder-only"
				v[i].Instruction = "Restricted operational sector."
			}
		}
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) updateVolunteerTask(c *gin.Context) {
	var in struct {
		Status string `json:"status" binding:"omitempty,oneof=completed active unassigned restricted"`
		Team   string `json:"team" binding:"omitempty,max=120"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, "invalid volunteer task update", err)
		return
	}
	if in.Status == "" && in.Team == "" {
		badRequest(c, "provide status or team", nil)
		return
	}
	v, err := s.Store.UpdateVolunteerTask(c, c.Param("id"), in.Status, in.Team)
	if err != nil {
		storeError(c, err, "volunteer task")
		return
	}
	id := ident(c)
	_ = s.Store.CreateAudit(c, models.AuditEvent{ID: "A-" + strconv.FormatInt(time.Now().UnixNano(), 10), ActorID: id.UserID, ActorRole: id.Role, Action: "volunteer.assignment.update", Entity: "volunteer_task", EntityID: v.ID, Detail: v.Team + " · " + v.Status, CreatedAt: time.Now()})
	c.JSON(http.StatusOK, v)
}
func (s Server) listActivities(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	v, err := s.Store.ListActivities(c, limit)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) listNotifications(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	v, err := s.Store.ListNotifications(c, limit)
	if err != nil {
		serverError(c, err)
		return
	}
	role := ident(c).Role
	if role != "Police" {
		filtered := make([]models.Notification, 0, len(v))
		for _, n := range v {
			allowed := false
			switch role {
			case "NGO":
				allowed = n.Kind == "volunteer" || n.Kind == "organization" || n.Kind == "privacy"
			case "Hospital":
				allowed = n.Kind == "organization" || n.Kind == "privacy"
			case "Family":
				allowed = n.Kind == "privacy"
			case "Citizen":
				allowed = n.Kind == "privacy"
			}
			if allowed {
				filtered = append(filtered, n)
			}
		}
		v = filtered
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) markNotificationsRead(c *gin.Context) {
	if err := s.Store.MarkAllNotificationsRead(c); err != nil {
		serverError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (s Server) familyUpdates(c *gin.Context) {
	if !s.requireCaseOwnerForFamily(c, c.Param("id")) {
		return
	}
	v, err := s.Store.ListFamilyUpdates(c, c.Param("id"))
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) listAudit(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	v, err := s.Store.ListAudit(c, limit)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) demoState(c *gin.Context) {
	v, err := s.Store.GetDemoState(c)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) advanceDemo(c *gin.Context) {
	id := ident(c)
	v, err := s.App.AdvanceDemo(c, id.UserID, id.Role)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (s Server) resetDemo(c *gin.Context) {
	v, err := s.App.ResetDemo(c)
	if err != nil {
		serverError(c, err)
		return
	}
	if s.Media != nil {
		if err := s.Media.Purge(); err != nil {
			serverError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, v)
}

func badRequest(c *gin.Context, msg string, err error) {
	detail := msg
	if err != nil {
		detail += " · " + err.Error()
	}
	c.JSON(http.StatusBadRequest, apiError{Error: detail, Code: "bad_request"})
}
func storeError(c *gin.Context, err error, entity string) {
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, apiError{Error: entity + " not found", Code: "not_found"})
		return
	}
	serverError(c, err)
}
func serverError(c *gin.Context, err error) {
	c.Error(err)
	c.JSON(http.StatusInternalServerError, apiError{Error: "the service could not complete this operation", Code: "internal_error"})
}
