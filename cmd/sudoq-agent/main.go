package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"sudoq/internal/agent/executor"
	"sudoq/pkg/models"

	"github.com/joho/godotenv"
)

type Agent struct {
	serverURL string
	token     string
	client    *http.Client
}

func NewAgent(serverURL, token string) *Agent {
	return &Agent{
		serverURL: serverURL,
		token:     token,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (a *Agent) poll() {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/agent/poll", a.serverURL), nil)
	if err != nil {
		log.Printf("Error creating poll request: %v", err)
		return
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", a.token))

	resp, err := a.client.Do(req)
	if err != nil {
		log.Printf("Error polling server: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		// No tasks available
		return
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Poll failed with status %d: %s", resp.StatusCode, string(body))
		return
	}

	var task models.ExecuteTaskRequest
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		log.Printf("Error decoding task: %v", err)
		return
	}

	log.Printf("Received task: script_id=%d", task.ScriptID)
	a.executeTask(task)
}

func (a *Agent) executeTask(task models.ExecuteTaskRequest) {
	// Execute the script
	logs, exitCode, err := executor.ExecuteScript(task.Content)

	success := err == nil && exitCode == 0

	if err != nil {
		logs = fmt.Sprintf("Execution error: %v\n%s", err, logs)
	}

	// Report results back to server
	result := models.ExecuteTaskResponse{
		ScriptID: task.ScriptID,
		Success:  success,
		Logs:     logs,
		ExitCode: exitCode,
	}

	a.reportResult(result)
}

func (a *Agent) reportResult(result models.ExecuteTaskResponse) {
	body, err := json.Marshal(result)
	if err != nil {
		log.Printf("Error marshaling result: %v", err)
		return
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/agent/report", a.serverURL), bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error creating report request: %v", err)
		return
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", a.token))
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		log.Printf("Error reporting result: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Report failed with status %d: %s", resp.StatusCode, string(body))
		return
	}

	log.Printf("Successfully reported script %d execution", result.ScriptID)
}

func (a *Agent) run() {
	log.Printf("Agent started, polling %s", a.serverURL)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		a.poll()
	}
}

func main() {
	if err := godotenv.Load("/etc/sudoq/.env.agent"); err != nil {
		log.Fatalf("Failed to get .env : %s", err.Error())
	}

	serverURL := os.Getenv("SUDOQ_SERVER_URL")
	if serverURL == "" {
		serverURL = "http://localhost:8080"
	}

	agentToken := os.Getenv("SUDOQ_AGENT_TOKEN")
	if agentToken == "" {
		log.Fatal("SUDOQ_AGENT_TOKEN environment variable is required")
	}

	agent := NewAgent(serverURL, agentToken)
	agent.run()
}
