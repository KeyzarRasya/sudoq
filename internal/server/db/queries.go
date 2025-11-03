package db

import (
	"database/sql"
	"time"

	"sudoq/pkg/models"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// User operations
func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(`
		SELECT id, name, email, password_hash, role, created_at
		FROM users WHERE email = $1
	`, email).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

func (s *Store) GetUserByID(id int) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(`
		SELECT id, name, email, password_hash, role, created_at
		FROM users WHERE id = $1
	`, id).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

// CreateUser creates a new user
func (s *Store) CreateUser(name, email, passwordHash, role string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(`
		INSERT INTO users (name, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, email, password_hash, role, created_at
	`, name, email, passwordHash, role, time.Now()).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt,
	)
	return &user, err
}

// VPS operations
func (s *Store) GetVPSByName(name string) (*models.VPS, error) {
	var vps models.VPS
	err := s.db.QueryRow(`
		SELECT id, name, assigned_manager, agent_token, status, last_seen_at, created_at
		FROM vps WHERE name = $1
	`, name).Scan(&vps.ID, &vps.Name, &vps.AssignedManager, &vps.AgentToken,
		&vps.Status, &vps.LastSeenAt, &vps.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &vps, err
}

func (s *Store) GetVPSByID(id int) (*models.VPS, error) {
	var vps models.VPS
	err := s.db.QueryRow(`
		SELECT id, name, assigned_manager, agent_token, status, last_seen_at, created_at
		FROM vps WHERE id = $1
	`, id).Scan(&vps.ID, &vps.Name, &vps.AssignedManager, &vps.AgentToken,
		&vps.Status, &vps.LastSeenAt, &vps.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &vps, err
}

func (s *Store) VerifyAgentToken(token string) (*models.VPS, error) {
	var vps models.VPS
	err := s.db.QueryRow(`
		SELECT id, name, assigned_manager, agent_token, status, last_seen_at, created_at
		FROM vps WHERE agent_token = $1
	`, token).Scan(&vps.ID, &vps.Name, &vps.AssignedManager, &vps.AgentToken,
		&vps.Status, &vps.LastSeenAt, &vps.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &vps, err
}

func (s *Store) CreateVPS(name string, agentToken string, assignedManager *int) (*models.VPS, error) {
	var vps models.VPS
	err := s.db.QueryRow(`
		INSERT INTO vps (name, assigned_manager, agent_token, status, created_at)
		VALUES ($1, $2, $3, 'active', $4)
		RETURNING id, name, assigned_manager, agent_token, status, last_seen_at, created_at
	`, name, assignedManager, agentToken, time.Now()).Scan(
		&vps.ID, &vps.Name, &vps.AssignedManager, &vps.AgentToken,
		&vps.Status, &vps.LastSeenAt, &vps.CreatedAt,
	)
	return &vps, err
}

func (s *Store) ListAllVPS() ([]models.VPS, error) {
	rows, err := s.db.Query(`
		SELECT id, name, assigned_manager, agent_token, status, last_seen_at, created_at
		FROM vps
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vpsList []models.VPS
	for rows.Next() {
		var vps models.VPS
		if err := rows.Scan(
			&vps.ID, &vps.Name, &vps.AssignedManager, &vps.AgentToken,
			&vps.Status, &vps.LastSeenAt, &vps.CreatedAt,
		); err != nil {
			return nil, err
		}
		vpsList = append(vpsList, vps)
	}
	return vpsList, nil
}

func (s *Store) ListVPSByManager(managerID int) ([]models.VPS, error) {
	rows, err := s.db.Query(`
		SELECT id, name, assigned_manager, agent_token, status, last_seen_at, created_at
		FROM vps
		WHERE assigned_manager = $1
		ORDER BY name ASC
	`, managerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vpsList []models.VPS
	for rows.Next() {
		var vps models.VPS
		if err := rows.Scan(
			&vps.ID, &vps.Name, &vps.AssignedManager, &vps.AgentToken,
			&vps.Status, &vps.LastSeenAt, &vps.CreatedAt,
		); err != nil {
			return nil, err
		}
		vpsList = append(vpsList, vps)
	}
	return vpsList, nil
}

func (s *Store) UpdateVPSLastSeen(vpsID int) error {
	_, err := s.db.Exec(`
		UPDATE vps SET last_seen_at = $1 WHERE id = $2
	`, time.Now(), vpsID)
	return err
}

// Script operations
func (s *Store) CreateScript(vpsID, submittedBy int, title, description, content string) (*models.Script, error) {
	var script models.Script
	err := s.db.QueryRow(`
		INSERT INTO scripts (vps_id, submitted_by, title, description, status, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'pending', $5, $6, $6)
		RETURNING id, vps_id, submitted_by, status, title, description, content, logs, exit_code, 
		          approved_by, created_at, updated_at, executed_at
	`, vpsID, submittedBy, title, description, content, time.Now()).Scan(
		&script.ID, &script.VPSID, &script.SubmittedBy, &script.Status, &script.Title,
		&script.Description, &script.Content, &script.Logs, &script.ExitCode,
		&script.ApprovedBy, &script.CreatedAt, &script.UpdatedAt, &script.ExecutedAt,
	)
	return &script, err
}

func (s *Store) GetScriptByID(id int) (*models.Script, error) {
	var script models.Script
	err := s.db.QueryRow(`
		SELECT id, vps_id, submitted_by, status, title, description, content, logs, exit_code, 
		       approved_by, created_at, updated_at, executed_at
		FROM scripts WHERE id = $1
	`, id).Scan(
		&script.ID, &script.VPSID, &script.SubmittedBy, &script.Status, &script.Title,
		&script.Description, &script.Content, &script.Logs, &script.ExitCode,
		&script.ApprovedBy, &script.CreatedAt, &script.UpdatedAt, &script.ExecutedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &script, err
}

func (s *Store) GetScriptsByUser(userID int) ([]models.Script, error) {
	rows, err := s.db.Query(`
		SELECT s.id, s.vps_id, v.name as vps_name, s.submitted_by, u.name as submitter,
		       s.status, s.title, s.description, s.content, s.logs, s.exit_code, 
		       s.approved_by, s.created_at, s.updated_at, s.executed_at
		FROM scripts s
		JOIN vps v ON s.vps_id = v.id
		JOIN users u ON s.submitted_by = u.id
		WHERE s.submitted_by = $1
		ORDER BY s.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []models.Script
	for rows.Next() {
		var script models.Script
		if err := rows.Scan(
			&script.ID, &script.VPSID, &script.VPSName, &script.SubmittedBy, &script.Submitter,
			&script.Status, &script.Title, &script.Description, &script.Content,
			&script.Logs, &script.ExitCode, &script.ApprovedBy, &script.CreatedAt,
			&script.UpdatedAt, &script.ExecutedAt,
		); err != nil {
			return nil, err
		}
		scripts = append(scripts, script)
	}
	return scripts, nil
}

func (s *Store) GetPendingScripts() ([]models.Script, error) {
	rows, err := s.db.Query(`
		SELECT s.id, s.vps_id, v.name as vps_name, s.submitted_by, u.name as submitter,
		       s.status, s.title, s.description, s.content, s.logs, s.exit_code, 
		       s.approved_by, s.created_at, s.updated_at, s.executed_at
		FROM scripts s
		JOIN vps v ON s.vps_id = v.id
		JOIN users u ON s.submitted_by = u.id
		WHERE s.status = 'pending'
		ORDER BY s.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []models.Script
	for rows.Next() {
		var script models.Script
		if err := rows.Scan(
			&script.ID, &script.VPSID, &script.VPSName, &script.SubmittedBy, &script.Submitter,
			&script.Status, &script.Title, &script.Description, &script.Content,
			&script.Logs, &script.ExitCode, &script.ApprovedBy, &script.CreatedAt,
			&script.UpdatedAt, &script.ExecutedAt,
		); err != nil {
			return nil, err
		}
		scripts = append(scripts, script)
	}
	return scripts, nil
}

func (s *Store) GetPendingScriptsByManager(managerID int) ([]models.Script, error) {
	rows, err := s.db.Query(`
		SELECT s.id, s.vps_id, v.name as vps_name, s.submitted_by, u.name as submitter,
		       s.status, s.title, s.description, s.content, s.logs, s.exit_code, 
		       s.approved_by, s.created_at, s.updated_at, s.executed_at
		FROM scripts s
		JOIN vps v ON s.vps_id = v.id
		JOIN users u ON s.submitted_by = u.id
		WHERE s.status = 'pending' AND v.assigned_manager = $1
		ORDER BY s.created_at DESC
	`, managerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []models.Script
	for rows.Next() {
		var script models.Script
		if err := rows.Scan(
			&script.ID, &script.VPSID, &script.VPSName, &script.SubmittedBy, &script.Submitter,
			&script.Status, &script.Title, &script.Description, &script.Content,
			&script.Logs, &script.ExitCode, &script.ApprovedBy, &script.CreatedAt,
			&script.UpdatedAt, &script.ExecutedAt,
		); err != nil {
			return nil, err
		}
		scripts = append(scripts, script)
	}
	return scripts, nil
}

func (s *Store) UpdateScriptStatus(scriptID int, status string, approvedBy *int) error {
	_, err := s.db.Exec(`
		UPDATE scripts 
		SET status = $1, approved_by = $2, updated_at = $3
		WHERE id = $4
	`, status, approvedBy, time.Now(), scriptID)
	return err
}

func (s *Store) UpdateScriptExecution(scriptID int, logs string, exitCode int, status string) error {
	now := time.Now()
	_, err := s.db.Exec(`
		UPDATE scripts 
		SET logs = $1, exit_code = $2, status = $3, executed_at = $4, updated_at = $5
		WHERE id = $6
	`, logs, exitCode, status, now, now, scriptID)
	return err
}

func (s *Store) GetApprovedScriptsForVPS(vpsID int) ([]models.Script, error) {
	rows, err := s.db.Query(`
		SELECT id, vps_id, submitted_by, status, title, description, content, logs, exit_code, 
		       approved_by, created_at, updated_at, executed_at
		FROM scripts 
		WHERE vps_id = $1 AND status = 'approved'
		ORDER BY created_at ASC
	`, vpsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []models.Script
	for rows.Next() {
		var script models.Script
		if err := rows.Scan(
			&script.ID, &script.VPSID, &script.SubmittedBy, &script.Status, &script.Title,
			&script.Description, &script.Content, &script.Logs, &script.ExitCode,
			&script.ApprovedBy, &script.CreatedAt, &script.UpdatedAt, &script.ExecutedAt,
		); err != nil {
			return nil, err
		}
		scripts = append(scripts, script)
	}
	return scripts, nil
}
