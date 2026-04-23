variable "project_name" {
  type        = string
  description = "Short name used to prefix DO resources."
  default     = "tigerbeetle"
}

variable "environment" {
  type        = string
  description = "Deployment environment tag (e.g. dev, staging)."
  default     = "dev"
}

variable "do_region" {
  type        = string
  description = "DigitalOcean region slug. Default sfo3 is the newer of the two active San Francisco datacenters (sfo1 retired; sfo2 and sfo3 active)."
  default     = "sfo3"
}

variable "droplet_size" {
  type        = string
  description = "DigitalOcean droplet size slug. --development mode relaxes the 6 GiB floor, so 4 GiB is workable for dev."
  default     = "s-2vcpu-4gb"
}

variable "droplet_image" {
  type        = string
  description = "DigitalOcean image slug. Ubuntu 24.04 has a modern systemd and io_uring-capable kernel."
  default     = "ubuntu-24-04-x64"
}

variable "volume_size_gb" {
  type        = number
  description = "Size of the attached block storage volume holding the TigerBeetle data file."
  default     = 50
}

variable "tigerbeetle_version" {
  type        = string
  description = "Pinned TigerBeetle release (from https://github.com/tigerbeetle/tigerbeetle/releases)."
  default     = "0.17.1"
}

variable "ssh_pubkey_path" {
  type        = string
  description = "Path to the local SSH public key uploaded to DigitalOcean and authorized on the droplet."
  default     = "~/.ssh/id_ed25519.pub"
}

variable "ssh_allowed_cidrs" {
  type        = list(string)
  description = "CIDRs permitted to reach port 22. Default is 0.0.0.0/0 because sshd is locked to pubkey-only auth via cloud-init (PasswordAuthentication no, PermitRootLogin prohibit-password). Tighten if you want defense-in-depth."
  default     = ["0.0.0.0/0"]

  validation {
    condition     = length(var.ssh_allowed_cidrs) > 0
    error_message = "ssh_allowed_cidrs must not be empty."
  }
}

variable "client_allowed_cidrs" {
  type        = list(string)
  description = "CIDRs permitted to reach TigerBeetle on port 3000. TigerBeetle has no built-in auth, so treat this as the primary access control."

  validation {
    condition     = length(var.client_allowed_cidrs) > 0
    error_message = "client_allowed_cidrs must not be empty — TigerBeetle has no built-in auth; the firewall is the perimeter."
  }
}

variable "tigerbeetle_port" {
  type        = number
  description = "Port TigerBeetle listens on."
  default     = 3000
}
