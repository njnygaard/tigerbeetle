output "droplet_ipv4" {
  description = "Public IPv4 address of the TigerBeetle droplet."
  value       = digitalocean_droplet.this.ipv4_address
}

output "droplet_ipv4_private" {
  description = "Private IPv4 address inside the VPC (for future multi-replica expansion)."
  value       = digitalocean_droplet.this.ipv4_address_private
}

output "cluster_id" {
  description = "128-bit TigerBeetle cluster ID as a decimal integer (what `tigerbeetle --cluster=` expects). The `random_id.cluster.hex` attribute is the same 128-bit value, but the CLI does not accept hex."
  value       = random_id.cluster.dec
}

output "ssh_command" {
  description = "Copy-pasteable SSH command for the droplet."
  value       = "ssh root@${digitalocean_droplet.this.ipv4_address}"
}

output "repl_command" {
  description = "Copy-pasteable TigerBeetle REPL command (requires local tigerbeetle binary)."
  value       = "tigerbeetle repl --cluster=${random_id.cluster.dec} --addresses=${digitalocean_droplet.this.ipv4_address}:${var.tigerbeetle_port}"
}
