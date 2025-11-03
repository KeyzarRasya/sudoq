package models

import "time"

// User represents a system user
type User struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"` // "developer", "manager", or "admin"
	CreatedAt    time.Time `json:"created_at"`
}

// VPS represents a virtual private server
type VPS struct {
	ID              int        `json:"id"`
	Name            string     `json:"name"`
	AssignedManager *int       `json:"assigned_manager,omitempty"`
	AgentToken      string     `json:"agent_token,omitempty"`
	Status          string     `json:"status"` // "active" or "inactive"
	LastSeenAt      *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Script represents a bash script submission
type Script struct {
	ID          int        `json:"id"`
	VPSID       int        `json:"vps_id"`
	VPSName     string     `json:"vps_name,omitempty"`
	SubmittedBy int        `json:"submitted_by"`
	Submitter   string     `json:"submitter,omitempty"`
	Status      string     `json:"status"` // pending, approved, rejected, executing, executed, failed
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Content     string     `json:"content"`
	Logs        *string    `json:"logs,omitempty"`
	ExitCode    *int       `json:"exit_code,omitempty"`
	ApprovedBy  *int       `json:"approved_by,omitempty"`
	Approver    string     `json:"approver,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ExecutedAt  *time.Time `json:"executed_at,omitempty"`
}

// LoginRequest for authentication
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse returns JWT token
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// SubmitScriptRequest for script submission
type SubmitScriptRequest struct {
	VPSName     string `json:"vps_name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
}

// CreateUserRequest for user registration
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"` // "developer", "manager", or "admin"
}

// CreateVPSRequest for VPS creation
type CreateVPSRequest struct {
	Name            string `json:"name"`
	AssignedManager *int   `json:"assigned_manager,omitempty"`
}

// CreateVPSResponse includes the generated agent token
type CreateVPSResponse struct {
	VPS        VPS    `json:"vps"`
	AgentToken string `json:"agent_token"`
}

// ListVPSResponse for listing VPS servers
type ListVPSResponse struct {
	VPSList []VPS `json:"vps_list"`
}

// ApproveRejectRequest for approval/rejection
type ApproveRejectRequest struct {
	ScriptID int `json:"script_id"`
}

// ExecuteTaskRequest sent from server to agent
type ExecuteTaskRequest struct {
	ScriptID int    `json:"script_id"`
	Content  string `json:"content"`
}

// ExecuteTaskResponse sent from agent to server
type ExecuteTaskResponse struct {
	ScriptID int    `json:"script_id"`
	Success  bool   `json:"success"`
	Logs     string `json:"logs"`
	ExitCode int    `json:"exit_code"`
}

// StatusResponse for checking script status
type StatusResponse struct {
	Scripts []Script `json:"scripts"`
}
