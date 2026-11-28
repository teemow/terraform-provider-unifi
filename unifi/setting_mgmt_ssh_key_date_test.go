package unifi

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// storedMgmtNumericSSHKeyDate is mgmt as a UCG Ultra on UniFi Network 11.0.104
// stores it: auto-upgrade on at 03:00, SSH with password authentication, and
// one device SSH key whose date is a JSON number.
func storedMgmtNumericSSHKeyDate() []map[string]any {
	return []map[string]any{{
		"key":                         "mgmt",
		"auto_upgrade":                true,
		"auto_upgrade_hour":           3,
		"x_ssh_enabled":               true,
		"x_ssh_auth_password_enabled": true,
		"x_ssh_username":              "admin",
		"x_ssh_keys": []any{map[string]any{
			"name":        "admin",
			"type":        "ssh-ed25519",
			"key":         "AAAAC3NzaC1lZDI1NTE5AAAAIExample",
			"comment":     "admin@example",
			"date":        1732000000,
			"fingerprint": "SHA256:example",
		}},
	}}
}

// Turning auto-upgrade off reads the mgmt setting first. With an SSH key date
// stored as a number, that read failed ("cannot unmarshal number into Go
// struct field .Alias.date of type string"). It now succeeds, the write sends
// only auto_upgrade, and a refresh reads the setting back.
func Test_settingResource_mgmtAutoUpgradeOffWithNumericSSHKeyDate(t *testing.T) {
	r, puts := newSettingsFakeController(t, storedMgmtNumericSSHKeyDate())
	attrs := map[string]any{
		"mgmt": map[string]any{"auto_upgrade": map[string]any{"enabled": false}},
	}

	created := settingCreate(t, r, attrs)
	want := map[string]map[string]any{"mgmt": {"key": "mgmt", "auto_upgrade": false}}
	if got := puts(); !reflect.DeepEqual(got, want) {
		t.Errorf("create wrote %v, want %v", got, want)
	}

	ctx := context.Background()
	read := &fwresource.ReadResponse{State: created.State, Identity: created.Identity}
	r.Read(ctx, fwresource.ReadRequest{State: created.State, Identity: created.Identity}, read)
	if read.Diagnostics.HasError() {
		t.Fatalf("Read: %v", read.Diagnostics)
	}
	var enabled types.Bool
	p := path.Root("mgmt").AtName("auto_upgrade").AtName("enabled")
	if d := read.State.GetAttribute(ctx, p, &enabled); d.HasError() {
		t.Fatalf("state: %v", d)
	}
	if enabled.IsNull() || enabled.ValueBool() {
		t.Errorf("refreshed mgmt.auto_upgrade.enabled = %v, want false", enabled)
	}
	if got := puts(); len(got) != 0 {
		t.Errorf("refresh wrote %v", got)
	}
}
