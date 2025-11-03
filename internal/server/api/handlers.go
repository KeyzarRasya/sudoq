package api

import (
	"encoding/json"
	"log"
	"net/http"

	"sudoq/internal/server/auth"
	"sudoq/internal/server/db"
	"sudoq/pkg/models"
)

type Handler struct {
	store *db.Store
}

func NewHandler(store *db.Store) *Handler {
	return &Handler{store: store}
}

// Login handles user authentication
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		log.Printf("Error getting user: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	if user == nil || !auth.CheckPassword(req.Password, user.PasswordHash) {
		respondError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		log.Printf("Error generating token: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	respondJSON(w, http.StatusOK, models.LoginResponse{
		Token: token,
		User:  *user,
	})
}

// CreateUser handles user registration (admin only)
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Check if caller is admin
	claims, ok := r.Context().Value("claims").(*auth.Claims)
	if ok && claims.Role != "admin" {
		respondError(w, http.StatusForbidden, "Only admins can create users")
		return
	}

	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.Name == "" || req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "Name, email, and password are required")
		return
	}

	// Validate role
	if req.Role != "developer" && req.Role != "manager" && req.Role != "admin" {
		respondError(w, http.StatusBadRequest, "Role must be 'developer', 'manager', or 'admin'")
		return
	}

	// Check if user already exists
	existingUser, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		log.Printf("Error checking existing user: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if existingUser != nil {
		respondError(w, http.StatusConflict, "User with this email already exists")
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Create user
	user, err := h.store.CreateUser(req.Name, req.Email, passwordHash, req.Role)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Generate token for immediate login
	token, err := auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		log.Printf("Error generating token: %v", err)
		respondError(w, http.StatusInternalServerError, "User created but failed to generate token")
		return
	}

	respondJSON(w, http.StatusCreated, models.LoginResponse{
		Token: token,
		User:  *user,
	})
}

// SubmitScript handles script submission from developers
func (h *Handler) SubmitScript(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	var req models.SubmitScriptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.Title == "" || req.Content == "" || req.VPSName == "" {
		respondError(w, http.StatusBadRequest, "Title, content, and vps_name are required")
		return
	}

	// Get VPS by name
	vps, err := h.store.GetVPSByName(req.VPSName)
	if err != nil {
		log.Printf("Error getting VPS: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if vps == nil {
		respondError(w, http.StatusNotFound, "VPS not found")
		return
	}

	// Create script
	script, err := h.store.CreateScript(vps.ID, claims.UserID, req.Title, req.Description, req.Content)
	if err != nil {
		log.Printf("Error creating script: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create script")
		return
	}

	respondJSON(w, http.StatusCreated, script)
}

// GetStatus returns scripts for the authenticated user
func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	var scripts []models.Script
	var err error

	if claims.Role == "manager" {
		// Managers see pending scripts for their assigned VPS
		scripts, err = h.store.GetPendingScriptsByManager(claims.UserID)
	} else if claims.Role == "admin" {
		// Admins see all pending scripts
		scripts, err = h.store.GetPendingScripts()
	} else {
		// Developers see their own scripts
		scripts, err = h.store.GetScriptsByUser(claims.UserID)
	}

	if err != nil {
		log.Printf("Error getting scripts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve scripts")
		return
	}

	respondJSON(w, http.StatusOK, models.StatusResponse{Scripts: scripts})
}

// ApproveScript handles script approval by managers
func (h *Handler) ApproveScript(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	if claims.Role != "manager" && claims.Role != "admin" {
		respondError(w, http.StatusForbidden, "Only managers and admins can approve scripts")
		return
	}

	var req models.ApproveRejectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	script, err := h.store.GetScriptByID(req.ScriptID)
	if err != nil {
		log.Printf("Error getting script: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if script == nil {
		respondError(w, http.StatusNotFound, "Script not found")
		return
	}

	if script.Status != "pending" {
		respondError(w, http.StatusBadRequest, "Script is not pending")
		return
	}

	// If manager, verify they manage this VPS
	if claims.Role == "manager" {
		vps, err := h.store.GetVPSByID(script.VPSID)
		if err != nil {
			log.Printf("Error getting VPS: %v", err)
			respondError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		if vps.AssignedManager == nil || *vps.AssignedManager != claims.UserID {
			respondError(w, http.StatusForbidden, "You are not the manager of this VPS")
			return
		}
	}

	// Update script status to approved
	if err := h.store.UpdateScriptStatus(req.ScriptID, "approved", &claims.UserID); err != nil {
		log.Printf("Error approving script: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to approve script")
		return
	}

	// Trigger execution on the agent (async)
	go h.notifyAgent(script.VPSID, req.ScriptID, script.Content)

	respondJSON(w, http.StatusOK, map[string]string{"message": "Script approved and queued for execution"})
}

// RejectScript handles script rejection by managers
func (h *Handler) RejectScript(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	if claims.Role != "manager" && claims.Role != "admin" {
		respondError(w, http.StatusForbidden, "Only managers and admins can reject scripts")
		return
	}

	var req models.ApproveRejectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	script, err := h.store.GetScriptByID(req.ScriptID)
	if err != nil {
		log.Printf("Error getting script: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if script == nil {
		respondError(w, http.StatusNotFound, "Script not found")
		return
	}

	if script.Status != "pending" {
		respondError(w, http.StatusBadRequest, "Script is not pending")
		return
	}

	// If manager, verify they manage this VPS
	if claims.Role == "manager" {
		vps, err := h.store.GetVPSByID(script.VPSID)
		if err != nil {
			log.Printf("Error getting VPS: %v", err)
			respondError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		if vps.AssignedManager == nil || *vps.AssignedManager != claims.UserID {
			respondError(w, http.StatusForbidden, "You are not the manager of this VPS")
			return
		}
	}

	if err := h.store.UpdateScriptStatus(req.ScriptID, "rejected", &claims.UserID); err != nil {
		log.Printf("Error rejecting script: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to reject script")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Script rejected"})
}

// CreateVPS handles VPS creation by admins
func (h *Handler) CreateVPS(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	if claims.Role != "admin" {
		respondError(w, http.StatusForbidden, "Only admins can create VPS")
		return
	}

	var req models.CreateVPSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "VPS name is required")
		return
	}

	// Check if VPS already exists
	existingVPS, err := h.store.GetVPSByName(req.Name)
	if err != nil {
		log.Printf("Error checking existing VPS: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if existingVPS != nil {
		respondError(w, http.StatusConflict, "VPS with this name already exists")
		return
	}

	// If manager assigned, verify they exist and are a manager
	if req.AssignedManager != nil {
		manager, err := h.store.GetUserByID(*req.AssignedManager)
		if err != nil {
			log.Printf("Error getting manager: %v", err)
			respondError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		if manager == nil {
			respondError(w, http.StatusBadRequest, "Manager not found")
			return
		}
		if manager.Role != "manager" {
			respondError(w, http.StatusBadRequest, "Assigned user must have manager role")
			return
		}
	}

	// Generate agent token
	agentToken := auth.GenerateAgentToken()

	// Create VPS
	vps, err := h.store.CreateVPS(req.Name, agentToken, req.AssignedManager)
	if err != nil {
		log.Printf("Error creating VPS: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create VPS")
		return
	}

	respondJSON(w, http.StatusCreated, models.CreateVPSResponse{
		VPS:        *vps,
		AgentToken: agentToken,
	})
}

// ListVPS returns VPS list (all for admins, assigned for managers)
func (h *Handler) ListVPS(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	var vpsList []models.VPS
	var err error

	if claims.Role == "admin" {
		// Admins see all VPS with tokens
		vpsList, err = h.store.ListAllVPS()
	} else if claims.Role == "manager" {
		// Managers see only their assigned VPS with tokens
		vpsList, err = h.store.ListVPSByManager(claims.UserID)
	} else {
		respondError(w, http.StatusForbidden, "Only admins and managers can list VPS")
		return
	}

	if err != nil {
		log.Printf("Error listing VPS: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve VPS list")
		return
	}

	respondJSON(w, http.StatusOK, models.ListVPSResponse{VPSList: vpsList})
}

// WhoAmI returns current user information
func (h *Handler) WhoAmI(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("claims").(*auth.Claims)

	user, err := h.store.GetUserByID(claims.UserID)
	if err != nil {
		log.Printf("Error getting user: %v", err)
		respondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if user == nil {
		respondError(w, http.StatusNotFound, "User not found")
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// AgentPoll allows agents to poll for approved scripts
func (h *Handler) AgentPoll(w http.ResponseWriter, r *http.Request) {
	vps := r.Context().Value("vps").(*models.VPS)

	// Update last seen timestamp
	if err := h.store.UpdateVPSLastSeen(vps.ID); err != nil {
		log.Printf("Error updating VPS last seen: %v", err)
	}

	// Get approved scripts for this VPS
	scripts, err := h.store.GetApprovedScriptsForVPS(vps.ID)
	if err != nil {
		log.Printf("Error getting approved scripts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve scripts")
		return
	}

	// Return only the first script if available
	if len(scripts) > 0 {
		script := scripts[0]
		// Mark as executing
		if err := h.store.UpdateScriptStatus(script.ID, "executing", nil); err != nil {
			log.Printf("Error updating script status: %v", err)
		}

		respondJSON(w, http.StatusOK, models.ExecuteTaskRequest{
			ScriptID: script.ID,
			Content:  script.Content,
		})
		return
	}

	// No scripts available
	respondJSON(w, http.StatusNoContent, nil)
}

// AgentReport receives execution results from agents
func (h *Handler) AgentReport(w http.ResponseWriter, r *http.Request) {
	vps := r.Context().Value("vps").(*models.VPS)

	var result models.ExecuteTaskResponse
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	status := "executed"
	if !result.Success {
		status = "failed"
	}

	if err := h.store.UpdateScriptExecution(result.ScriptID, result.Logs, result.ExitCode, status); err != nil {
		log.Printf("Error updating script execution: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to update script")
		return
	}

	log.Printf("VPS %s executed script %d: success=%v, exit_code=%d",
		vps.Name, result.ScriptID, result.Success, result.ExitCode)

	respondJSON(w, http.StatusOK, map[string]string{"message": "Execution result recorded"})
}

// notifyAgent attempts to push execution request to agent (optional enhancement)
// For MVP, agents will poll for approved scripts
func (h *Handler) notifyAgent(vpsID, scriptID int, content string) {
	vps, err := h.store.GetVPSByID(vpsID)
	if err != nil || vps == nil {
		log.Printf("Error getting VPS for notification: %v", err)
		return
	}

	log.Printf("Script %d approved for VPS %s. Agent will pick it up on next poll.", scriptID, vps.Name)
	// In a production system, you might push to a webhook or use websockets
	// For MVP, the agent polls the /agent/poll endpoint
}

// Helper functions
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
