package provider_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/abtme/terraform-provider-cyberpanel/internal/provider"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"cyberpanel": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	for _, env := range []string{"CYBERPANEL_URL", "CYBERPANEL_ADMIN_USER", "CYBERPANEL_ADMIN_PASS"} {
		if v := os.Getenv(env); v == "" {
			t.Fatalf("%s must be set for acceptance tests", env)
		}
	}
}

// ── User ──────────────────────────────────────────────────────────────────

func TestAccUserResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig("tfaccuser", "acc@test.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("cyberpanel_user.test", "username", "tfaccuser"),
					resource.TestCheckResourceAttr("cyberpanel_user.test", "email", "acc@test.com"),
				),
			},
			{
				ResourceName:            "cyberpanel_user.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func testAccUserConfig(username, email string) string {
	return `
provider "cyberpanel" {}

resource "cyberpanel_user" "test" {
  username       = "` + username + `"
  first_name     = "Terraform"
  last_name      = "Acceptance"
  email          = "` + email + `"
  password       = "AccT3stP@ss!"
  websites_limit = 2
}
`
}

// ── Website ───────────────────────────────────────────────────────────────

func TestAccWebsiteResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWebsiteConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("cyberpanel_website.test", "domain", "tfacc.example.com"),
					resource.TestCheckResourceAttr("cyberpanel_website.test", "php_version", "PHP 8.2"),
				),
			},
		},
	})
}

func testAccWebsiteConfig() string {
	return `
provider "cyberpanel" {}

resource "cyberpanel_user" "site_owner" {
  username       = "tfaccsiteowner"
  first_name     = "Terraform"
  last_name      = "Acceptance"
  email          = "siteowner@test.com"
  password       = "AccT3stP@ss!"
  websites_limit = 2
}

resource "cyberpanel_website" "test" {
  domain      = "tfacc.example.com"
  owner       = cyberpanel_user.site_owner.username
  owner_email = cyberpanel_user.site_owner.email
  php_version = "PHP 8.2"
}
`
}

// ── Database ──────────────────────────────────────────────────────────────

func TestAccDatabaseResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDatabaseConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("cyberpanel_database.test", "db_name", "tfaccdb"),
				),
			},
		},
	})
}

func testAccDatabaseConfig() string {
	return `
provider "cyberpanel" {}

resource "cyberpanel_user" "db_owner" {
  username       = "tfaccdbown"
  first_name     = "Terraform"
  last_name      = "Acceptance"
  email          = "dbown@test.com"
  password       = "AccT3stP@ss!"
  websites_limit = 1
}

resource "cyberpanel_website" "db_site" {
  domain      = "tfaccdb.example.com"
  owner       = cyberpanel_user.db_owner.username
  owner_email = cyberpanel_user.db_owner.email
}

resource "cyberpanel_database" "test" {
  domain      = cyberpanel_website.db_site.domain
  db_name     = "tfaccdb"
  db_user     = "tfaccdbuser"
  db_password = "DbAccP@ss!"
  owner       = cyberpanel_user.db_owner.username
}
`
}
