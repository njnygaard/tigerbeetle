# infra

Infrastructure for LucraSystems' TigerBeetle deployment.

## What this provisions

A single DigitalOcean droplet running a single-replica TigerBeetle cluster with `--development` flag, data file on an attached block storage volume.
This is a development shape.
Docs-recommended production shape is 6 replicas; that is not implemented here.

See the design plan at `plans/Lucra/deploy-tigerbeetle-digitalocean.md` in the `~/development/context` workspace for context and decisions.

## Prerequisites

1. OpenTofu >= 1.5 (`brew install opentofu`).
2. A DigitalOcean API token with read + write scope.
   Generate at https://cloud.digitalocean.com/account/api/tokens.
3. Export the token:
   ```sh
   export DIGITALOCEAN_TOKEN=dop_v1_...
   ```
4. An SSH key pair.
   Default is `~/.ssh/id_ed25519.pub` — override `ssh_pubkey_path` if you use a different key.
5. Your current public IP.
   ```sh
   curl -s https://ifconfig.me
   ```

## First-time setup

```sh
cd infra/tofu
cp dev.auto.tfvars.example dev.auto.tfvars
# edit dev.auto.tfvars — at minimum, set ssh_allowed_cidrs and client_allowed_cidrs to your public IP
tofu init
```

`dev.auto.tfvars` is auto-loaded by OpenTofu (the `*.auto.tfvars` suffix is part of the auto-load list), so no `-var-file` flag is needed on `plan`/`apply`/`destroy`.

## Deploy

```sh
tofu plan
tofu apply
```

On success, OpenTofu prints four outputs:

- `droplet_ipv4` — public IP.
- `cluster_id` — the 128-bit hex cluster ID.
  You will need this for any client.
- `ssh_command` — `ssh root@<ip>`.
- `repl_command` — copy-paste to connect the local `tigerbeetle` binary to the cluster.

The droplet takes ~60-90 seconds after `apply` returns before `cloud-init` finishes installing and starting TigerBeetle.
Watch progress:

```sh
ssh root@$(tofu output -raw droplet_ipv4) tail -f /var/log/cloud-init-output.log
```

## Verify

```sh
# Service status
ssh root@$(tofu output -raw droplet_ipv4) systemctl status tigerbeetle

# Volume mounted, data file present
ssh root@$(tofu output -raw droplet_ipv4) 'findmnt /var/lib/tigerbeetle && ls -la /var/lib/tigerbeetle/'

# Port reachable from your operator IP
nc -vz $(tofu output -raw droplet_ipv4) 3000

# REPL smoke test (requires local tigerbeetle binary)
eval "$(tofu output -raw repl_command)"
```

In the REPL:

```
create_accounts id=1 ledger=700 code=10 flags=0
create_accounts id=2 ledger=700 code=10 flags=0
create_transfers id=1 debit_account_id=1 credit_account_id=2 amount=100 ledger=700 code=10 flags=0
lookup_accounts id=1
lookup_accounts id=2
```

Expected: account 1 shows `debits_posted=100`, account 2 shows `credits_posted=100`.

## Destroy

```sh
tofu destroy
```

Removes the droplet, volume, firewall, VPC, and SSH key.
Data in the volume is destroyed.

## Notes

- TigerBeetle has no built-in auth. The DigitalOcean firewall restricts port 3000 to `client_allowed_cidrs`; treat that list as your only access control.
- The cluster ID is randomly generated once at first `apply` and persisted in OpenTofu state.
  It does not change on subsequent applies.
  If you lose state, you lose the ability to connect to an existing cluster (the cluster ID is embedded in the data file).
- `--development` mode relaxes TigerBeetle's memory-locking and direct-IO requirements.
  Do not use this shape for production.
- Binary is pinned to the `tigerbeetle_version` variable (default `0.17.1`).
  To upgrade: bump the variable, `tofu apply`, SSH to the droplet, `systemctl restart tigerbeetle`.
  The replace-and-restart happens via cloud-init only on droplet creation; manual upgrade is currently out of scope.
