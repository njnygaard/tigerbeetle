resource "digitalocean_vpc" "this" {
  name     = "${local.name_prefix}-vpc"
  region   = var.do_region
  ip_range = "10.20.30.0/24"
}

resource "digitalocean_firewall" "this" {
  name = "${local.name_prefix}-fw"

  droplet_ids = [digitalocean_droplet.this.id]

  inbound_rule {
    protocol         = "tcp"
    port_range       = "22"
    source_addresses = var.ssh_allowed_cidrs
  }

  inbound_rule {
    protocol         = "tcp"
    port_range       = tostring(var.tigerbeetle_port)
    source_addresses = var.client_allowed_cidrs
  }

  inbound_rule {
    protocol         = "icmp"
    source_addresses = var.ssh_allowed_cidrs
  }

  outbound_rule {
    protocol              = "tcp"
    port_range            = "1-65535"
    destination_addresses = ["0.0.0.0/0", "::/0"]
  }

  outbound_rule {
    protocol              = "udp"
    port_range            = "1-65535"
    destination_addresses = ["0.0.0.0/0", "::/0"]
  }

  outbound_rule {
    protocol              = "icmp"
    destination_addresses = ["0.0.0.0/0", "::/0"]
  }
}
