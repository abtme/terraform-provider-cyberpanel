terraform {
  required_providers {
    cyberpanel = {
      source  = "registry.terraform.io/abtme/cyberpanel"
      version = "~> 0.1"
    }
  }
}

provider "cyberpanel" {
  # url        = "https://myserver.com:8090"   # or set CYBERPANEL_URL
  # admin_user = "admin"                        # or set CYBERPANEL_ADMIN_USER
  # admin_pass = "s3cr3t"                       # or set CYBERPANEL_ADMIN_PASS
  # insecure   = true                           # set when using a self-signed certificate
}

# ── User ──────────────────────────────────────────────────────────────────
resource "cyberpanel_user" "alice" {
  username       = "alice"
  first_name     = "Alice"
  last_name      = "Smith"
  email          = "alice@example.com"
  password       = "S3cur3P@ss!"
  package        = "Default"
  websites_limit = 5
}

# ── Website ───────────────────────────────────────────────────────────────
resource "cyberpanel_website" "example" {
  domain      = "example.com"
  owner_email = cyberpanel_user.alice.email
  package     = "Default"
  owner       = cyberpanel_user.alice.username
  php_version = "PHP 8.2"
  ssl         = 0 # use cyberpanel_ssl resource below instead
}

# ── DNS records ───────────────────────────────────────────────────────────
resource "cyberpanel_dns_record" "a_root" {
  domain  = cyberpanel_website.example.domain
  name    = "example.com"
  type    = "A"
  content = "1.2.3.4"
  ttl     = 3600
}

resource "cyberpanel_dns_record" "www" {
  domain  = cyberpanel_website.example.domain
  name    = "www.example.com"
  type    = "CNAME"
  content = "example.com"
}

resource "cyberpanel_dns_record" "mx" {
  domain  = cyberpanel_website.example.domain
  name    = "example.com"
  type    = "MX"
  content = "mail.example.com"
  ttl     = 3600
}

# ── Database ──────────────────────────────────────────────────────────────
resource "cyberpanel_database" "app" {
  domain      = cyberpanel_website.example.domain
  db_name     = "appdb"
  db_user     = "appuser"
  db_password = "DbP@ss123"
  owner       = cyberpanel_user.alice.username
}

# ── Email account ─────────────────────────────────────────────────────────
resource "cyberpanel_email_account" "info" {
  domain    = cyberpanel_website.example.domain
  mail_user = "info"
  password  = "M@ilP@ss!"
}

# ── SSL (Let's Encrypt) ───────────────────────────────────────────────────
resource "cyberpanel_ssl" "example" {
  domain = cyberpanel_website.example.domain
}

# ── Backup ────────────────────────────────────────────────────────────────
resource "cyberpanel_backup" "example" {
  website = cyberpanel_website.example.domain
}
