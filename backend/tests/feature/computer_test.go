package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/machines"
	"app/models"
	"app/tests"
)

var report = map[string]any{
	"cpu_percent": 42.5, "memory_used": 8, "memory_total": 16, "disk_used": 100, "disk_total": 500,
	"uptime_seconds": 3600, "hostname": "pc", "platform": "windows", "cores": 8,
}

type keyAnswer struct {
	Key string `json:"key"`
}

func connect(t *testing.T, client *laraveltest.Client, user models.User) string {
	t.Helper()
	res := client.ActingAs(&user).PostJSON("/api/computer", map[string]any{"name": "Mi PC"}).AssertCreated()

	return res.JSON[keyAnswer]().Key
}

func TestComputerIsConnectedOncePerUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/computer", map[string]any{"name": "x"}).AssertUnauthorized()
	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().AssertJSONPath("computer", nil)
	connect(t, client, user)
	client.ActingAs(&user).PostJSON("/api/computer", map[string]any{"name": "Otro"}).AssertUnprocessable()
}

func TestAgentReportsAppearInThePanel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := connect(t, client, user)

	client.PostJSON("/api/agent/metrics", report).AssertUnauthorized()
	client.WithToken("vgl_wrong").PostJSON("/api/agent/metrics", report).AssertUnauthorized()
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertNoContent()

	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().
		AssertJSONPath("computer.online", true).
		AssertJSONPath("computer.latest.cpu_percent", 42.5).
		AssertJSONPath("computer.machine.hostname", "pc").
		AssertJSONCount("computer.buckets", 288).
		AssertJSONPath("computer.buckets.287.samples", 1)
}

func TestAgentReportsAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := connect(t, client, user)

	bad := func(field string, value any) map[string]any {
		body := map[string]any{}
		for k, v := range report {
			body[k] = v
		}
		body[field] = value

		return body
	}
	client.WithToken(key).PostJSON("/api/agent/metrics", bad("cpu_percent", 150)).AssertUnprocessable()
	client.WithToken(key).PostJSON("/api/agent/metrics", bad("memory_used", 99)).AssertUnprocessable()
	client.WithToken(key).PostJSON("/api/agent/metrics", bad("disk_used", -1)).AssertUnprocessable()
}

func TestRotatedKeyCancelsTheOldOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	old := connect(t, client, user)

	fresh := client.ActingAs(&user).PostJSON("/api/computer/key", nil).AssertOK().JSON[keyAnswer]().Key

	client.WithToken(old).PostJSON("/api/agent/metrics", report).AssertUnauthorized()
	client.WithToken(fresh).PostJSON("/api/agent/metrics", report).AssertNoContent()
}

func TestDisconnectedComputerKeyStopsWorking(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	key := connect(t, client, user)

	// Someone else's disconnect does not touch it.
	client.ActingAs(&other).DeleteJSON("/api/computer").AssertNotFound()
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertNoContent()

	client.ActingAs(&user).DeleteJSON("/api/computer").AssertNoContent()
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertUnauthorized()
	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().AssertJSONPath("computer", nil)
}

func TestNobodySeesAnotherUsersComputer(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	key := connect(t, client, owner)
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertNoContent()

	client.ActingAs(&other).GetJSON("/api/computer").AssertOK().AssertJSONPath("computer", nil)
	client.ActingAs(&other).PostJSON("/api/computer/key", nil).AssertNotFound()
}

func TestTheKeyIsStoredOnlyAsAHash(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := connect(t, client, user)

	machine, err := machines.Computer(client.Context(), user.ID)
	if err != nil || machine == nil {
		t.Fatal(err)
	}
	if machine.KeyHash == key || len(machine.KeyHash) != 64 {
		t.Fatal("the key must be stored hashed")
	}
	client.ActingAs(&user).GetJSON("/api/computer").AssertOK().AssertJSONMissingPath("computer.machine.key_hash")
}

func TestOldMetricsArePruned(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	connect(t, client, user)
	machine, _ := machines.Computer(ctx, user.ID)

	now := time.Now()
	for _, age := range []time.Duration{machines.Retention + time.Hour, time.Hour} {
		if err := machines.Record(ctx, machine, machines.Report{}, now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := machines.Prune(ctx, now); err != nil || n != 1 {
		t.Fatalf("pruned %d, err %v", n, err)
	}
	count, _ := model.Query[models.MachineMetric]().Count(ctx)
	if count != 1 {
		t.Fatalf("%d metrics left", count)
	}
}

func TestServersBelongToTheirOwnerAndAreListedWithTheComputer(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	connect(t, client, owner)

	client.PostJSON("/api/servers", map[string]any{"name": "x"}).AssertUnauthorized()
	created := client.ActingAs(&owner).PostJSON("/api/servers", map[string]any{"name": "Web 1"}).AssertCreated()
	answer := created.JSON[serverAnswer]()
	key := answer.Key
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertNoContent()

	client.ActingAs(&owner).GetJSON("/api/machines").AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.machine.kind", "computer").
		AssertJSONPath("1.machine.kind", "server").
		AssertJSONPath("1.online", true)
	client.ActingAs(&other).GetJSON("/api/machines").AssertOK().AssertJSON([]any{})

	path := "/api/servers/" + strconv.FormatInt(answer.Machine.ID, 10)
	client.ActingAs(&other).DeleteJSON(path).AssertNotFound()
	client.ActingAs(&other).PostJSON(path+"/key", nil).AssertNotFound()
	client.ActingAs(&owner).DeleteJSON("/api/servers/999999").AssertNotFound()

	fresh := client.ActingAs(&owner).PostJSON(path+"/key", nil).AssertOK().JSON[keyAnswer]().Key
	client.WithToken(key).PostJSON("/api/agent/metrics", report).AssertUnauthorized()
	client.WithToken(fresh).PostJSON("/api/agent/metrics", report).AssertNoContent()

	client.ActingAs(&owner).DeleteJSON(path).AssertNoContent()
	client.WithToken(fresh).PostJSON("/api/agent/metrics", report).AssertUnauthorized()
	client.ActingAs(&owner).GetJSON("/api/machines").AssertOK().AssertJSONCount("", 1)
}

func TestServersAreLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for range machines.MaxServers {
		client.ActingAs(&user).PostJSON("/api/servers", map[string]any{"name": "s"}).AssertCreated()
	}
	client.ActingAs(&user).PostJSON("/api/servers", map[string]any{"name": "s"}).AssertUnprocessable()
}

type serverAnswer struct {
	Key     string `json:"key"`
	Machine struct {
		ID int64 `json:"id"`
	} `json:"machine"`
}

func TestMachineDashboardAnswersEveryRangeAndOnlyToItsOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	created := client.ActingAs(&owner).PostJSON("/api/servers", map[string]any{"name": "Web 1"}).AssertCreated().JSON[serverAnswer]()
	client.WithToken(created.Key).PostJSON("/api/agent/metrics", report).AssertNoContent()
	path := "/api/machines/" + strconv.FormatInt(created.Machine.ID, 10)

	client.GetJSON(path).AssertUnauthorized()
	client.ActingAs(&other).GetJSON(path).AssertNotFound()
	client.ActingAs(&owner).GetJSON("/api/machines/999999").AssertNotFound()
	client.ActingAs(&owner).GetJSON(path + "?range=1y").AssertUnprocessable()

	for _, c := range []struct {
		name    string
		buckets int
		seconds int
	}{{"1h", 60, 60}, {"6h", 72, 300}, {"24h", 288, 300}, {"7d", 168, 3600}} {
		client.ActingAs(&owner).GetJSON(path+"?range="+c.name).AssertOK().
			AssertJSONPath("range", c.name).
			AssertJSONPath("bucket_seconds", c.seconds).
			AssertJSONCount("buckets", c.buckets).
			AssertJSONPath("latest.cpu_percent", 42.5).
			AssertJSONPath("buckets."+strconv.Itoa(c.buckets-1)+".samples", 1)
	}
	client.ActingAs(&owner).GetJSON(path).AssertOK().AssertJSONPath("range", "24h")
}
