# The top-level settings block is still named `terraform { }` in OpenTofu 1.11.
# OpenTofu has not yet introduced a `tofu { }` alias, so this one keyword stays literal.
terraform {
  required_version = ">= 1.5.0"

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
