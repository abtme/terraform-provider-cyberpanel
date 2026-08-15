# terraform-provider-cyberpanel

A Terraform provider for [CyberPanel](https://cyberpanel.net/) built with the
[Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework).

## Requirements

| Tool      | Version  |
|-----------|----------|
| Go        | ≥ 1.21   |
| Terraform | ≥ 1.3.0  |

## Resources

| Resource                       | Description                              |
|--------------------------------|------------------------------------------|
| `cyberpanel_user`              | User account                             |
| `cyberpanel_website`           | Website / virtual host (OpenLiteSpeed)   |
| `cyberpanel_dns_record`        | DNS record in PowerDNS                   |
| `cyberpanel_database`          | MySQL database + user                    |
| `cyberpanel_email_account`     | Mailbox                                  |
| `cyberpanel_ssl`               | Let's Encrypt SSL certificate            |
| `cyberpanel_backup`            | Website backup snapshot                  |

## Authentication

CyberPanel uses admin username + password in every API call.

```hcl
provider "cyberpanel" {
  url        = "https://myserver.com:8090"
  admin_user = "admin"
  admin_pass = "s3cr3t"
}
```

Or via environment variables (recommended — keeps secrets out of state):

```bash
export CYBERPANEL_URL="https://myserver.com:8090"
export CYBERPANEL_ADMIN_USER="admin"
export CYBERPANEL_ADMIN_PASS="s3cr3t"
```

Enable API access in CyberPanel first:
*Users → API Access → Enable* for the admin account.

## Quick Start

```hcl
terraform {
  required_providers {
    cyberpanel = {
      source  = "registry.terraform.io/abtme/cyberpanel"
      version = "~> 0.1"
    }
  }
}

provider "cyberpanel" {}   # reads env vars

resource "cyberpanel_user" "alice" {
  username       = "alice"
  first_name     = "Alice"
  last_name      = "Smith"
  email          = "alice@example.com"
  password       = "S3cur3P@ss!"
  websites_limit = 5
}

resource "cyberpanel_website" "site" {
  domain      = "example.com"
  owner       = cyberpanel_user.alice.username
  owner_email = cyberpanel_user.alice.email
  php_version = "PHP 8.2"
}

resource "cyberpanel_ssl" "site" {
  domain = cyberpanel_website.site.domain
}
```

## Local Development

```bash
make install

cat > ~/.terraformrc <<'EOF'
provider_installation {
  dev_overrides {
    "registry.terraform.io/abtme/cyberpanel" = "/home/<you>/.terraform.d/plugins/…"
  }
  direct {}
}
EOF

terraform -chdir=examples/provider init
terraform -chdir=examples/provider apply
```

## Running Tests

```bash
# Unit tests
make test

# Acceptance tests (live CyberPanel instance required)
export CYBERPANEL_URL="https://myserver.com:8090"
export CYBERPANEL_ADMIN_USER="admin"
export CYBERPANEL_ADMIN_PASS="s3cr3t"
make testacc
```

## CyberPanel API Notes

- The API listens on port **8090** by default.
- All requests are JSON POST to `https://host:8090/api/<endpoint>`.
- A `status: 1` in the response body indicates success; any other value is an error.
- CyberPanel does not currently expose a `deleteSSL` endpoint — the
  `cyberpanel_ssl` resource therefore no-ops on destroy.
- Token format changed between CyberPanel builds (Base64 in v2.3 build 4,
  SHA-256 in v2.3 build 7+). The client uses plain `adminUser`/`adminPass`
  which works across all versions.

## Publishing to the Terraform Registry

1. Replace `abtme` with your actual GitHub org/username throughout.
2. Tag a release: `git tag v0.1.0 && git push origin v0.1.0`
3. GoReleaser will build cross-platform binaries via GitHub Actions.
4. Follow the [Terraform Registry publishing guide](https://developer.hashicorp.com/terraform/registry/providers/publishing).
