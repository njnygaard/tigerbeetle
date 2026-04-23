# The top-level settings block is still named `terraform { }` in OpenTofu 1.11.
# OpenTofu has not yet introduced a `tofu { }` alias, so this one keyword stays literal.
terraform {
  required_version = ">= 1.10.0" # use_lockfile requires OpenTofu 1.10+

  required_providers {
    digitalocean = {
      source  = "digitalocean/digitalocean"
      version = "~> 2.45"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }

  # Remote state in DO Spaces (S3-compatible). Credentials come from env vars:
  #   AWS_ACCESS_KEY_ID     = Spaces access key ID
  #   AWS_SECRET_ACCESS_KEY = Spaces secret
  # Generate at https://cloud.digitalocean.com/account/api/tokens (Spaces Keys tab).
  # State locking uses S3 conditional PUT on the key itself (`use_lockfile = true`) -
  # no DynamoDB needed; DO Spaces supports this via S3-compatible semantics.
  backend "s3" {
    bucket = "lucra-terraform-state"
    key    = "tigerbeetle/dev/terraform.tfstate"
    region = "us-east-1" # ignored by DO Spaces but required by the S3 SDK

    endpoints = {
      s3 = "https://sfo3.digitaloceanspaces.com"
    }

    # DO Spaces does not implement the AWS control-plane APIs these checks touch.
    skip_credentials_validation = true
    skip_metadata_api_check     = true
    skip_region_validation      = true
    skip_requesting_account_id  = true
    skip_s3_checksum            = true # DO rejects the default SHA-256 object checksum

    use_lockfile = true
  }
}

provider "digitalocean" {}

resource "random_id" "cluster" {
  byte_length = 16
}

locals {
  name_prefix = "${var.project_name}-${var.environment}"

  cloud_init = templatefile("${path.module}/cloud-init.yaml.tofutpl", {
    tigerbeetle_version = var.tigerbeetle_version
    cluster_id          = random_id.cluster.dec
    volume_name         = "${local.name_prefix}-data"
  })
}
