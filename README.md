# sudoq - Secure Script Execution Platform

A platform that allows developers to submit bash scripts for approval, and if approved, those scripts are executed on specific VPS servers with root privileges via a secure agent.

## Architecture

```
┌─────────────┐         ┌──────────────┐         ┌─────────────┐
│             │  REST   │              │  REST   │             │
│  sudoq CLI  ├────────►│ sudoq-server ├────────►│ sudoq-agent │
│             │  HTTPS  │              │  HTTPS  │   (on VPS)  │
└─────────────┘         └──────┬───────┘         └─────────────┘
                               │
                               ▼
                        ┌─────────────┐
                        │ PostgreSQL  │
                        └─────────────┘
```

## Components

1. **sudoq-server** - Central REST API server
2. **sudoq-agent** - Lightweight agent running on VPS servers
3. **sudoq CLI** - Command-line interface for developers/managers

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 13+
- Bash (for script execution)

### 1. Build

```bash
make build
# Or manually:
# go build -o bin/sudoq-server ./cmd/sudoq-server
# go build -o bin/sudoq-agent ./cmd/sudoq-agent
# go build -o bin/sudoq ./cmd/sudoq
```

### 2. Database Setup

```bash
make db-setup
# Or manually:
# createdb sudoq
# psql sudoq < migrations/001_initial_schema.sql
```

### 3. Create Admin User

```bash
# Generate password hash
make hash-password PASSWORD=admin123

# Insert admin (or use provided default)
psql sudoq << EOF
INSERT INTO users (name, email, password_hash, role) VALUES
  ('System Admin', 'admin@example.com', '\$2a\$10\$<your-hash>', 'admin');
EOF
```

### 4. Start Server

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/sudoq?sslmode=disable"
export JWT_SECRET="your-secret-key-change-in-production"
make run-server
```

### 5. Setup via CLI

```bash
# Login as admin
./bin/sudoq login
# admin@example.com / admin123

# Create users
./bin/sudoq register --role=manager
./bin/sudoq register --role=developer

# Create VPS
./bin/sudoq vps create production --manager=2

# Start agent on VPS with token from above
export SUDOQ_AGENT_TOKEN="<token-from-vps-create>"
make run-agent
```

See [SETUP_GUIDE.md](SETUP_GUIDE.md) for detailed instructions.

### Database Setup

```bash
# Create database
createdb sudoq

# Run migrations
psql sudoq < migrations/001_initial_schema.sql

# Create initial admin user (IMPORTANT: Do this first!)
psql sudoq << EOF
-- Hash for 'admin123' - CHANGE THIS IN PRODUCTION!
INSERT INTO users (name, email, password_hash, role) VALUES
  ('System Admin', 'admin@example.com', '\$2a\$10\$rVEQzN5xN8Y.xV5H5xQhxeHKqV5jC8c5H5xQhxeHKqV5jC8c5H5xQh', 'admin');
EOF

# Note: Use 'sudoq register' command to create other users after logging in as admin
```

### Build All Components

```bash
# Build server
go build -o bin/sudoq-server ./cmd/sudoq-server

# Build agent
go build -o bin/sudoq-agent ./cmd/sudoq-agent

# Build CLI
go build -o bin/sudoq ./cmd/sudoq
```

### Running the Server

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/sudoq?sslmode=disable"
export JWT_SECRET="your-secret-key-change-in-production"
export PORT="8080"

./bin/sudoq-server
```

### Running the Agent (on VPS)

```bash
export SUDOQ_SERVER_URL="http://your-server:8080"
export SUDOQ_AGENT_TOKEN="alpha-secret-token-12345"

./bin/sudoq-agent
```

### Using the CLI

```bash
# Login as admin first
./bin/sudoq login
# Enter: admin@example.com / admin123

# Check who you are
./bin/sudoq whoami

# Create VPS (admin only)
./bin/sudoq vps create alpha --manager=2
./bin/sudoq vps create beta

# List VPS (admin sees all with tokens, manager sees assigned)
./bin/sudoq vps list

# Register users (admin only)
./bin/sudoq register --role=developer
./bin/sudoq register --role=manager

# Login as developer
./bin/sudoq login
# Enter: developer@example.com / password

# Submit a script with title and description
./bin/sudoq submit ./deploy.sh \
  --vps=alpha \
  --title="Deploy v1.0" \
  --description="Deploys new version with database migrations"

# Check status
./bin/sudoq status

# Login as manager
./bin/sudoq login
# Enter: manager@example.com / password

# Approve a script (manager only for assigned VPS)
./bin/sudoq approve 1

# Reject a script (manager only for assigned VPS)
./bin/sudoq reject 2

# Logout
./bin/sudoq logout
```

## API Endpoints

### Public Endpoints

#### POST /api/users
Register a new user account.

**Request:**
```json
{
  "name": "Alice Developer",
  "email": "alice@example.com",
  "password": "securepassword123",
  "role": "developer"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "name": "Alice Developer",
    "email": "alice@example.com",
    "role": "developer",
    "created_at": "2025-11-02T10:00:00Z"
  }
}
```

**Validation:**
- `name`, `email`, and `password` are required
- `role` must be either "developer" or "manager"
- Email must be unique
- Returns 409 Conflict if email already exists

#### POST /api/login
Authenticate and receive JWT token.

**Request:**
```json
{
  "email": "alice@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "name": "Alice Developer",
    "email": "alice@example.com",
    "role": "developer"
  }
}
```

### User Endpoints (Requires JWT)

#### POST /api/submit
Submit a bash script for execution.

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Request:**
```json
{
  "vps_name": "alpha",
  "title": "Deploy v1.0",
  "description": "Deploys new version with database migrations",
  "content": "#!/bin/bash\necho 'Hello World'"
}
```

**Response:**
```json
{
  "id": 1,
  "vps_id": 1,
  "submitted_by": 1,
  "status": "pending",
  "title": "Deploy v1.0",
  "description": "Deploys new version with database migrations",
  "content": "#!/bin/bash\necho 'Hello World'",
  "created_at": "2025-11-02T10:00:00Z",
  "updated_at": "2025-11-02T10:00:00Z"
}
```

**Validation:**
- `vps_name`, `title`, and `content` are required
- VPS must exist

#### GET /api/status
Get scripts (pending for managers, own scripts for developers, all pending for admins).

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Response:**
```json
{
  "scripts": [
    {
      "id": 1,
      "vps_id": 1,
      "vps_name": "alpha",
      "submitted_by": 1,
      "submitter": "Alice Developer",
      "status": "executed",
      "title": "Deploy v1.0",
      "description": "Deploys new version",
      "logs": "Hello World\n",
      "exit_code": 0,
      "created_at": "2025-11-02T10:00:00Z"
    }
  ]
}
```

#### POST /api/approve
Approve a script (managers for their VPS, admins for all).

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Request:**
```json
{
  "script_id": 1
}
```

**Response:**
```json
{
  "message": "Script approved and queued for execution"
}
```

**Authorization:**
- Managers can only approve scripts for VPS they manage
- Admins can approve any script

#### POST /api/reject
Reject a script (managers for their VPS, admins for all).

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Request:**
```json
{
  "script_id": 1
}
```

**Response:**
```json
{
  "message": "Script rejected"
}
```

**Authorization:**
- Managers can only reject scripts for VPS they manage
- Admins can reject any script

#### GET /api/whoami
Get current user information.

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Response:**
```json
{
  "id": 1,
  "name": "Alice Developer",
  "email": "alice@example.com",
  "role": "developer",
  "created_at": "2025-11-02T10:00:00Z"
}
```

#### POST /api/vps
Create a new VPS (admin only).

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Request:**
```json
{
  "name": "production-server",
  "assigned_manager": 2
}
```

**Response:**
```json
{
  "vps": {
    "id": 1,
    "name": "production-server",
    "assigned_manager": 2,
    "status": "active",
    "created_at": "2025-11-02T10:00:00Z"
  },
  "agent_token": "abc123...xyz"
}
```

**Important:** The agent token is only returned once. Save it securely!

#### GET /api/vps
List VPS servers.

**Headers:**
```
Authorization: Bearer <jwt-token>
```

**Response:**
```json
{
  "vps_list": [
    {
      "id": 1,
      "name": "production-server",
      "assigned_manager": 2,
      "agent_token": "abc123...xyz",
      "status": "active",
      "last_seen_at": "2025-11-02T10:05:00Z",
      "created_at": "2025-11-02T10:00:00Z"
    }
  ]
}
```

**Authorization:**
- Admins see all VPS with agent tokens
- Managers see only their assigned VPS with agent tokens
- Developers cannot access this endpoint

### Agent Endpoints (Requires Agent Token)

#### GET /agent/poll
Poll for approved scripts to execute.

**Headers:**
```
Authorization: Bearer <agent-token>
```

**Response (task available):**
```json
{
  "script_id": 1,
  "content": "#!/bin/bash\necho 'Hello World'"
}
```

**Response (no tasks):**
```
HTTP 204 No Content
```

#### POST /agent/report
Report execution results back to server.

**Headers:**
```
Authorization: Bearer <agent-token>
```

**Request:**
```json
{
  "script_id": 1,
  "success": true,
  "logs": "Hello World\n",
  "exit_code": 0
}
```

**Response:**
```json
{
  "message": "Execution result recorded"
}
```

## Workflow

### Admin Setup

1. Admin logs in and creates VPS servers
2. Admin assigns managers to VPS servers
3. Admin creates user accounts (developers and managers)

### Developer Submits Script

1. Developer creates a bash script: `deploy.sh`
2. Developer runs: `sudoq submit deploy.sh --vps=alpha --title="Deploy v1.0" --description="Deployment details"`
3. CLI sends script to server with authentication
4. Server validates VPS exists and saves script with status `pending`

### Manager Reviews Script

1. Manager runs: `sudoq status` (sees pending scripts for their assigned VPS)
2. Manager reviews the script title, description, and content
3. Manager runs: `sudoq approve <script_id>` or `sudoq reject <script_id>`
4. Server verifies manager is assigned to the VPS
5. Server updates script status

### Agent Executes Script

1. Agent polls server every 5 seconds: `GET /agent/poll`
2. If approved script exists, server returns it and marks as `executing`
3. Agent executes the script safely in a temporary file
4. Agent reports results back: `POST /agent/report`
5. Server updates script with logs, exit code, and status

## Security Considerations

### Authentication
- JWT tokens for user authentication (24-hour expiry)
- Separate agent tokens for VPS authentication
- Passwords hashed with bcrypt

### Script Execution
- Scripts executed in temporary directory
- No shell injection (direct bash execution)
- Environment isolated per execution
- Timeout protection recommended (add to executor)

### Future Enhancements
- Add execution timeout to prevent infinite loops
- Script content validation (syntax checking)
- Rate limiting on submissions
- Audit logging for all actions
- Webhook notifications for approvals/rejections
- Script execution history and rollback
- Multi-VPS parallel execution
- Script templates and versioning

## Configuration

### Environment Variables

**Server:**
- `DATABASE_URL` - PostgreSQL connection string
- `JWT_SECRET` - Secret for JWT signing
- `PORT` - HTTP server port (default: 8080)

**Agent:**
- `SUDOQ_SERVER_URL` - Server URL (default: http://localhost:8080)
- `SUDOQ_AGENT_TOKEN` - Agent authentication token

**CLI:**
- Config stored in `~/.sudoq/config.json`

## Testing

### Manual Testing

```bash
# 1. Start server
./bin/sudoq-server

# 2. Login as admin (in another terminal)
./bin/sudoq login
# Enter: admin@example.com / admin123

./bin/sudoq whoami

# 3. Create users
./bin/sudoq register --role=manager
# Enter: Bob Manager, bob@example.com, manager123

./bin/sudoq register --role=developer
# Enter: Alice Developer, alice@example.com, developer123

# 4. Create VPS and assign to manager (Bob's ID is 2)
./bin/sudoq vps create alpha --manager=2
# Save the agent token!

# 5. Start agent with the token (in another terminal)
export SUDOQ_AGENT_TOKEN="<token-from-step-4>"
./bin/sudoq-agent

# 6. Login as developer (in another terminal)
./bin/sudoq logout
./bin/sudoq login
# Enter: alice@example.com / developer123

# 7. Submit script
echo "#!/bin/bash\ndate\necho 'Deployment complete'" > test.sh
./bin/sudoq submit test.sh \
  --vps=alpha \
  --title="Test Deployment" \
  --description="Testing the deployment pipeline"

./bin/sudoq status

# 8. Login as manager
./bin/sudoq logout
./bin/sudoq login
# Enter: bob@example.com / manager123

# 9. Check assigned VPS
./bin/sudoq vps list

# 10. Review and approve
./bin/sudoq status
./bin/sudoq approve 1

# 11. Check execution (wait a few seconds)
./bin/sudoq status

# 12. As developer, check results
./bin/sudoq logout
./bin/sudoq login
# Enter: alice@example.com / developer123

./bin/sudoq status
```

## Deployment

### Server Deployment

```bash
# Build for production
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o sudoq-server ./cmd/sudoq-server

# Use systemd service
sudo cp sudoq-server /usr/local/bin/
sudo systemctl enable sudoq-server
sudo systemctl start sudoq-server
```

### Agent Deployment

```bash
# Build for target platform
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o sudoq-agent ./cmd/sudoq-agent

# Use systemd service on each VPS
sudo cp sudoq-agent /usr/local/bin/
sudo systemctl enable sudoq-agent
sudo systemctl start sudoq-agent
```

## License

MIT