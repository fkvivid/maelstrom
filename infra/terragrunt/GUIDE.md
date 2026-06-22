# Terragrunt + Azure remote backend

Use this guide to provision Maelstrom infrastructure with **Terragrunt** and store Terraform state in **Azure Blob Storage** (not on your laptop).

## How it fits together

```
┌─────────────────────────────────────────────────────────────┐
│  Azure Storage (bootstrap — created once)                   │
│  maelstrom-tfstate-rg / maelstromtfstate / container tfstate │
│  └── dev/terraform.tfstate   ← remote state lives here      │
└─────────────────────────────────────────────────────────────┘
                              ▲
                              │ terragrunt init / apply
┌─────────────────────────────┴───────────────────────────────┐
│  infra/terragrunt/dev/terragrunt.hcl                        │
│    include root.hcl  → remote_state backend "azurerm"       │
│    source = environments/dev Terraform modules                │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│  Azure resources (created by apply)                         │
│  RG, ACR, Storage, AKS, optional Front Door                 │
└─────────────────────────────────────────────────────────────┘
```

**Key files**

| File | Role |
|------|------|
| `infra/terragrunt/root.hcl` | Remote backend config (storage account + container) |
| `infra/terragrunt/dev/terragrunt.hcl` | Points at `infra/environments/dev` (copies all of `infra/` so modules resolve) |
| `infra/terragrunt/dev/terraform.tfvars` | Your variable values (copy from `.example`) |
| `infra/environments/dev/` | Actual Terraform modules (unchanged by Terragrunt) |

---

## Prerequisites

Install:

```bash
# macOS
brew install terraform terragrunt azure-cli

# Verify
terraform version   # >= 1.5
terragrunt --version
az version
```

Log in to Azure:

```bash
az login
az account list -o table
az account set --subscription "<your-subscription-id>"
```

Optional — export for Terraform Azure provider (usually auto-detected from `az login`):

```bash
export ARM_SUBSCRIPTION_ID="$(az account show --query id -o tsv)"
export ARM_TENANT_ID="$(az account show --query tenantId -o tsv)"
```

---

## Step 1 — Bootstrap remote state storage (one time)

The state storage account **must exist before** `terragrunt init`. It cannot be created by the same stack that stores state in it.

From the repo root:

```bash
chmod +x scripts/tf-bootstrap-backend.sh
./scripts/tf-bootstrap-backend.sh
```

Custom location / names:

```bash
TFSTATE_SA=maelstromtfstateyourname ./scripts/tf-bootstrap-backend.sh --location eastus
```

If you change the storage account name, edit `infra/terragrunt/root.hcl`:

```hcl
locals {
  backend_resource_group_name  = "maelstrom-tfstate-rg"
  backend_storage_account_name = "maelstromtfstateyourname"  # must match
  backend_container_name       = "tfstate"
}
```

**Verify bootstrap:**

```bash
az storage blob list \
  --account-name maelstromtfstate \
  --container-name tfstate \
  --auth-mode login \
  -o table
# Empty is OK before first apply
```

---

## Step 2 — Configure variables

```bash
cd infra/terragrunt/dev
cp terraform.tfvars.example terraform.tfvars
```

Edit `terraform.tfvars` — at minimum check `location`, `aks_node_count`, and `aks_vm_size`.

You can also override inputs in `terragrunt.hcl` under `inputs = { ... }`; `terraform.tfvars` in the same folder is the usual place for secrets-free config.

---

## Step 3 — Initialize Terragrunt (connect remote backend)

```bash
cd infra/terragrunt/dev
terragrunt init
```

**Success looks like:**

```
Initializing the backend...
Successfully configured the backend "azurerm"!
Terraform has been successfully initialized!
```

Terragrunt generates a `backend.tf` in its cache directory pointing at Azure Blob Storage. State key for this stack:

```
dev/terraform.tfstate
```

(because `key = "${path_relative_to_include()}/terraform.tfstate"` in `root.hcl`)

**If init fails with auth errors:**

```bash
az login
az account show

# Your user needs Storage Blob Data Contributor on the state account:
az role assignment create \
  --assignee "$(az ad signed-in-user show --query id -o tsv)" \
  --role "Storage Blob Data Contributor" \
  --scope "$(az storage account show -n maelstromtfstate -g maelstrom-tfstate-rg --query id -o tsv)"
```

---

## Step 4 — Plan and apply

```bash
terragrunt plan
terragrunt apply
```

Or from repo root:

```bash
make tg-plan
make tg-apply
```

**Confirm state is in the cloud (not only local):**

```bash
az storage blob list \
  --account-name maelstromtfstate \
  --container-name tfstate \
  --auth-mode login \
  -o table
```

You should see `dev/terraform.tfstate` after apply.

Local cache (safe to delete; state remains in Azure):

```
infra/terragrunt/dev/.terragrunt-cache/
```

---

## Step 5 — Read outputs

```bash
cd infra/terragrunt/dev
terragrunt output
terragrunt output -raw acr_login_server
terragrunt output -raw aks_name
terragrunt output -raw resource_group_name
terragrunt output -raw storage_primary_access_key   # sensitive
```

Use these for `scripts/deploy-azure.sh` (see [infra/README.md](../README.md)).

---

## Day-to-day commands

| Task | Command |
|------|---------|
| Plan | `terragrunt plan` |
| Apply | `terragrunt apply` |
| Destroy | `terragrunt destroy` |
| Refresh outputs | `terragrunt output` |
| Format | `terragrunt hcl fmt` |
| Validate | `terragrunt validate` |
| Force unlock (stuck lock) | `terragrunt force-unlock <LOCK_ID>` |

Run from `infra/terragrunt/dev` or use Makefile targets at repo root.

---

## CI / GitHub Actions

For pipelines, use a service principal or OIDC instead of `az login`:

```bash
export ARM_CLIENT_ID="..."
export ARM_CLIENT_SECRET="..."      # or OIDC without secret
export ARM_SUBSCRIPTION_ID="..."
export ARM_TENANT_ID="..."
```

Grant the principal **Contributor** on the workload subscription and **Storage Blob Data Contributor** on the **tfstate** storage account.

Example workflow step:

```yaml
- name: Terragrunt apply
  working-directory: infra/terragrunt/dev
  run: |
    terragrunt init -input=false
    terragrunt apply -auto-approve -input=false
```

---

## Troubleshooting

### "storage account not found"

Bootstrap was not run, or `root.hcl` names don't match. Re-run `./scripts/tf-bootstrap-backend.sh` or fix names in `root.hcl`.

### "AuthorizationFailed" on backend

Your identity lacks blob permissions on the **state** storage account (separate from workload RG). Add **Storage Blob Data Contributor** on `maelstromtfstate`.

### State still on laptop only

You ran `terraform` inside `infra/environments/dev` instead of `terragrunt` in `infra/terragrunt/dev`. Always use Terragrunt for remote state, or add a `backend "azurerm"` block to plain Terraform.

### "SubscriptionNotFound" during bootstrap

`az account show` can still print an ID while resource APIs reject it (stale login, wrong tenant, or **Microsoft.Storage not registered**).

```bash
az login
az account list -o table
az account set --subscription "<subscription-id-or-name>"

# Check provider (must be Registered)
az provider show -n Microsoft.Storage --query registrationState -o tsv

# Re-run bootstrap (script now registers providers automatically)
./scripts/tf-bootstrap-backend.sh
```

If the resource group was created but storage failed, re-running the script is safe — it skips existing resources.

### AKS VM size not allowed in region

Your subscription may not offer every SKU in every region (e.g. `Standard_D4s_v5` vs `Standard_D4s_v7` in eastus).

```bash
az aks get-versions --location eastus -o table
az vm list-skus --location eastus --size Standard_D --all -o table | head
```

Set an allowed size in `infra/terragrunt/dev/terraform.tfvars`:

```hcl
aks_vm_size = "Standard_D4s_v7"
```

Then `terragrunt apply` again (partial apply is fine — RG/ACR/storage already exist).

### Storage account name already taken

Storage account names are global. Pick a unique name:

```bash
TFSTATE_SA=maelstromtf$(whoami) ./scripts/tf-bootstrap-backend.sh
```

Update `backend_storage_account_name` in `root.hcl`.

### Migrating from local state

If you previously applied with plain Terraform locally:

```bash
cd infra/terragrunt/dev
terragrunt init
# When prompted to migrate state, answer yes
```

---

## Adding another environment (e.g. prod)

```bash
mkdir -p infra/terragrunt/prod
```

`infra/terragrunt/prod/terragrunt.hcl`:

```hcl
include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "${dirname(dirname(find_in_parent_folders("root.hcl")))}//environments/dev"
}

inputs = {
  project     = "maelstrom"
  environment = "prod"
  location    = "eastus"
}
```

State key becomes `prod/terraform.tfstate` automatically via `path_relative_to_include()`.

---

## Related docs

- [infra/README.md](../README.md) — AKS deploy, images, ingress
- [scripts/tf-bootstrap-backend.sh](../../scripts/tf-bootstrap-backend.sh) — backend bootstrap script
