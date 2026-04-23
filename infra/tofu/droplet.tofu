resource "digitalocean_ssh_key" "this" {
  name       = "${local.name_prefix}-operator"
  public_key = file(pathexpand(var.ssh_pubkey_path))
}

resource "digitalocean_volume" "data" {
  name                     = "${local.name_prefix}-data"
  region                   = var.do_region
  size                     = var.volume_size_gb
  initial_filesystem_type  = "ext4"
  initial_filesystem_label = "tigerbeetle"
  description              = "TigerBeetle data file volume (${local.name_prefix})"
}

resource "digitalocean_droplet" "this" {
  name     = "${local.name_prefix}-01"
  region   = var.do_region
  size     = var.droplet_size
  image    = var.droplet_image
  vpc_uuid = digitalocean_vpc.this.id

  ssh_keys   = [digitalocean_ssh_key.this.fingerprint]
  volume_ids = [digitalocean_volume.data.id]

  user_data = local.cloud_init

  tags = [
    "tigerbeetle",
    var.environment,
    var.project_name,
  ]

  # cloud-init runs once at first boot. Without this, cosmetic edits to the
  # cloud-init template force a droplet replacement on the next apply.
  # Intentional rebuilds still work via `tofu taint digitalocean_droplet.this`.
  lifecycle {
    ignore_changes = [user_data]
  }
}
