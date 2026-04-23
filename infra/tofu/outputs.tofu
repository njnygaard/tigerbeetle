output "droplet_ipv4" {
  description = "Public IPv4 address of the TigerBeetle droplet."
  value       = digitalocean_droplet.this.ipv4_address
}

output "droplet_ipv4_private" {
  description = "Private IPv4 address inside the VPC (for future multi-replica expansion)."
  value       = digitalocean_droplet.this.ipv4_address_private
}

output "cluster_id" {
  description = "128-bit TigerBeetle cluster ID (hex). Needed by the REPL and any client."
  value       = random_id.cluster.hex
}

output "ssh_command" {
  description = "Copy-pasteable SSH command for the droplet."
  value       = "ssh root@${digitalocean_droplet.this.ipv4_address}"
}

output "repl_command" {
  description = "Copy-pasteable TigerBeetle REPL command (requires local tigerbeetle binary)."
  value       = "tigerbeetle repl --cluster=${random_id.cluster.hex} --addresses=${digitalocean_droplet.this.ipv4_address}:${var.tigerbeetle_port}"
}
