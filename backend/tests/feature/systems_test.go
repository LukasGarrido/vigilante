package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/systems"
	"app/tests"
)

type systemAnswer struct {
	ID        int64   `json:"id"`
	MachineID *int64  `json:"machine_id"`
	SiteIDs   []int64 `json:"site_ids"`
}

func newSite(t *testing.T, client *laraveltest.Client, user models.User, name string) models.Site {
	t.Helper()
	site := models.Site{UserID: user.ID, Name: name, URL: "https://example.com/" + name}
	if err := model.Create(client.Context(), &site); err != nil {
		t.Fatal(err)
	}

	return site
}

func newServer(t *testing.T, client *laraveltest.Client, user models.User) int64 {
	t.Helper()

	return client.ActingAs(&user).PostJSON("/api/servers", map[string]any{"name": "Web 1"}).AssertCreated().JSON[serverAnswer]().Machine.ID
}

func systemPath(id int64) string { return "/api/systems/" + strconv.FormatInt(id, 10) }

func TestSystemGroupsAMachineAndSites(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	machine := newServer(t, client, owner)
	a, b := newSite(t, client, owner, "a"), newSite(t, client, owner, "b")

	client.GetJSON("/api/systems").AssertUnauthorized()
	created := client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "Tienda", "machine_id": machine, "site_ids": []int64{a.ID, b.ID}}).
		AssertCreated().JSON[systemAnswer]()
	if created.MachineID == nil || *created.MachineID != machine || len(created.SiteIDs) != 2 {
		t.Fatalf("unexpected answer %+v", created)
	}

	client.ActingAs(&owner).GetJSON("/api/systems").AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.name", "Tienda").
		AssertJSONCount("0.site_ids", 2)
	client.ActingAs(&owner).GetJSON("/api/sites").AssertOK().AssertJSONPath("0.system_id", created.ID)

	// A system may have no machine and no sites.
	client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "Vacío"}).AssertCreated().AssertJSONPath("site_ids", []any{})
}

func TestSystemRefusesWhatIsNotTheUsers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	theirMachine := newServer(t, client, other)
	theirSite := newSite(t, client, other, "theirs")

	client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "x", "machine_id": theirMachine}).AssertUnprocessable()
	client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "x", "site_ids": []int64{theirSite.ID}}).AssertUnprocessable()
	client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "x", "site_ids": []int64{999999}}).AssertUnprocessable()
	client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": ""}).AssertUnprocessable()

	saved, _ := model.Query[models.Site]().WhereEq("id", theirSite.ID).Get(client.Context())
	if saved[0].SystemID != nil {
		t.Fatal("a site of another user must stay as it was")
	}
}

func TestSystemsAreSeenAndChangedOnlyByTheirOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	created := client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "Tienda"}).AssertCreated().JSON[systemAnswer]()

	client.ActingAs(&other).GetJSON("/api/systems").AssertOK().AssertJSON([]any{})
	client.ActingAs(&other).PutJSON(systemPath(created.ID), map[string]any{"name": "Mío"}).AssertNotFound()
	client.ActingAs(&other).DeleteJSON(systemPath(created.ID)).AssertNotFound()
	client.ActingAs(&owner).GetJSON("/api/systems").AssertOK().AssertJSONPath("0.name", "Tienda")
}

func TestUpdatingASystemReleasesAndMovesSites(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	a, b, c := newSite(t, client, owner, "a"), newSite(t, client, owner, "b"), newSite(t, client, owner, "c")

	first := client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "Uno", "site_ids": []int64{a.ID, b.ID}}).AssertCreated().JSON[systemAnswer]()
	second := client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "Dos", "site_ids": []int64{c.ID}}).AssertCreated().JSON[systemAnswer]()

	// Uno keeps b and takes c, which leaves Dos; a is released.
	client.ActingAs(&owner).PutJSON(systemPath(first.ID), map[string]any{"name": "Uno", "site_ids": []int64{b.ID, c.ID}}).AssertOK()

	systemOf := func(id int64) *int64 {
		sites, _ := model.Query[models.Site]().WhereEq("id", id).Get(client.Context())

		return sites[0].SystemID
	}
	if systemOf(a.ID) != nil || *systemOf(b.ID) != first.ID || *systemOf(c.ID) != first.ID {
		t.Fatal("the sites did not move as expected")
	}
	client.ActingAs(&owner).GetJSON("/api/systems").AssertOK().AssertJSONCount("1.site_ids", 0)
	_ = second
}

func TestDeletingASystemOrItsMachineKeepsTheRest(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	machine := newServer(t, client, owner)
	site := newSite(t, client, owner, "a")
	created := client.ActingAs(&owner).PostJSON("/api/systems", map[string]any{"name": "Tienda", "machine_id": machine, "site_ids": []int64{site.ID}}).
		AssertCreated().JSON[systemAnswer]()

	client.ActingAs(&owner).DeleteJSON("/api/servers/" + strconv.FormatInt(machine, 10)).AssertNoContent()
	client.ActingAs(&owner).GetJSON("/api/systems").AssertOK().AssertJSONPath("0.machine_id", nil).AssertJSONCount("0.site_ids", 1)

	client.ActingAs(&owner).DeleteJSON(systemPath(created.ID)).AssertNoContent()
	client.ActingAs(&owner).GetJSON("/api/systems").AssertOK().AssertJSON([]any{})
	client.ActingAs(&owner).GetJSON("/api/sites").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.system_id", nil)
}

func TestSystemsAreLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for range systems.Max {
		client.ActingAs(&user).PostJSON("/api/systems", map[string]any{"name": "s"}).AssertCreated()
	}
	client.ActingAs(&user).PostJSON("/api/systems", map[string]any{"name": "s"}).AssertUnprocessable()
}
