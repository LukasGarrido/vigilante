package feature_test

import (
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func withProcesses(processes ...map[string]any) map[string]any {
	body := map[string]any{}
	for k, v := range report {
		body[k] = v
	}
	body["processes"] = processes

	return body
}

func process(name string, running bool, count int) map[string]any {
	return map[string]any{"name": name, "running": running, "count": count, "cpu_percent": 3.5, "memory_used": 1000}
}

func TestWatchedProcessesAppearAndTheLastReadingReplacesTheOlder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := connect(t, client, user)

	client.WithToken(key).PostJSON("/api/agent/metrics", withProcesses(process("nginx", true, 2), process("postgres", false, 0))).AssertNoContent()
	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().
		AssertJSONCount("computer.processes", 2).
		AssertJSONPath("computer.processes.0.name", "nginx").
		AssertJSONPath("computer.processes.0.running", true).
		AssertJSONPath("computer.processes.0.count", 2).
		AssertJSONPath("computer.processes.1.running", false)

	// Watching less, or nothing, leaves only what was reported last.
	client.WithToken(key).PostJSON("/api/agent/metrics", withProcesses(process("nginx", true, 1))).AssertNoContent()
	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().AssertJSONCount("computer.processes", 1)
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertNoContent()
	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().AssertJSONCount("computer.processes", 0)
}

func TestProcessReportsAcceptOnlyPlainNames(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := connect(t, client, user)
	send := func(processes ...map[string]any) {
		client.WithToken(key).PostJSON("/api/agent/metrics", withProcesses(processes...)).AssertUnprocessable()
	}

	send(process("/usr/sbin/nginx -g daemon off;", true, 1))
	send(process("nginx --secret=abc", true, 1))
	send(process("", true, 1))
	send(process(strings.Repeat("a", 41), true, 1))
	send(process("nginx", true, 1), process("NGINX", true, 1))
	bad := process("nginx", true, 1)
	bad["cpu_percent"] = 400
	send(bad)

	many := make([]map[string]any, 0, 11)
	for i := range 11 {
		many = append(many, process("p"+strings.Repeat("x", i), true, 1))
	}
	send(many...)

	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().AssertJSONCount("computer.processes", 0)
}

func TestProcessesBelongToTheirMachineAndDieWithIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	key := connect(t, client, user)
	client.WithToken(key).PostJSON("/api/agent/metrics", withProcesses(process("nginx", true, 1))).AssertNoContent()

	client.ActingAs(&other).GetJSON("/api/computer").AssertOK().AssertJSONPath("computer", nil)

	client.ActingAs(&user).DeleteJSON("/api/computer").AssertNoContent()
	client.WithToken(key).PostJSON("/api/agent/metrics", withProcesses(process("nginx", true, 1))).AssertUnauthorized()
}
