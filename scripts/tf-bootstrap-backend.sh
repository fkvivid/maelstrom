#!/usr/bin/env bash
# Bootstrap Azure Storage for Terraform / Terragrunt remote state.
# Run once per subscription before `terragrunt init`.
#
# Usage:
#   ./scripts/tf-bootstrap-backend.sh
#   ./scripts/tf-bootstrap-backend.sh --location westeurope
#   ARM_SUBSCRIPTION_ID=<id> ./scripts/tf-bootstrap-backend.sh
#
# Override defaults with env vars:
#   TFSTATE_RG=maelstrom-tfstate-rg
#   TFSTATE_SA=maelstromtfstate123   # must be globally unique, lowercase
#   TFSTATE_CONTAINER=tfstate

set -euo pipefail

LOCATION="eastus"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --location)
      LOCATION="$2"
      shift 2
      ;;
    -h|--help)
      sed -n '1,15p' "$0"
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

RG="${TFSTATE_RG:-maelstrom-tfstate-rg}"
SA="${TFSTATE_SA:-maelstromtfstate}"
CONTAINER="${TFSTATE_CONTAINER:-tfstate}"

AZ_SUB="${ARM_SUBSCRIPTION_ID:-}"

echo "==> Checking Azure CLI login"
az account show >/dev/null 2>&1 || { echo "Run: az login"; exit 1; }

if [[ -n "$AZ_SUB" ]]; then
  echo "    Setting subscription: $AZ_SUB"
  az account set --subscription "$AZ_SUB"
fi

SUB_ID="$(az account show --query id -o tsv)"
SUB_NAME="$(az account show --query name -o tsv)"
SUB_STATE="$(az account show --query state -o tsv)"

echo "    Subscription: $SUB_NAME ($SUB_ID) state=$SUB_STATE"

if [[ "$SUB_STATE" != "Enabled" ]]; then
  echo "ERROR: Subscription is not Enabled. Pick another:" >&2
  az account list -o table >&2
  exit 1
fi

if ! az account get-access-token --subscription "$SUB_ID" --resource https://management.azure.com/ >/dev/null 2>&1; then
  echo "ERROR: Cannot get a management token for this subscription." >&2
  echo "Try: az login" >&2
  echo "     az account list -o table" >&2
  echo "     az account set --subscription \"<valid-id>\"" >&2
  exit 1
fi

az_common=(--subscription "$SUB_ID")

register_provider() {
  local ns="$1"
  local state
  state="$(az provider show --namespace "$ns" "${az_common[@]}" --query registrationState -o tsv 2>/dev/null || echo Unknown)"
  if [[ "$state" == "Registered" ]]; then
    echo "    $ns: Registered"
    return
  fi
  echo "    $ns: $state — registering (can take 1–3 min)..."
  az provider register --namespace "$ns" "${az_common[@]}" --wait
}

echo "==> Ensuring resource providers are registered"
register_provider Microsoft.Storage
register_provider Microsoft.Resources

echo "==> Creating resource group: $RG ($LOCATION)"
az group create --name "$RG" --location "$LOCATION" "${az_common[@]}" --output none

echo "==> Creating storage account: $SA"
if az storage account show --name "$SA" --resource-group "$RG" "${az_common[@]}" >/dev/null 2>&1; then
  echo "    Storage account already exists"
else
  if ! az storage account create \
    --name "$SA" \
    --resource-group "$RG" \
    --location "$LOCATION" \
    --sku Standard_LRS \
    --min-tls-version TLS1_2 \
    --allow-blob-public-access false \
    "${az_common[@]}" \
    --output none; then
    echo "" >&2
    echo "ERROR: storage account create failed." >&2
    echo "Common fixes:" >&2
    echo "  1. az login && az account set --subscription \"$SUB_ID\"" >&2
    echo "  2. Name taken globally — retry with: TFSTATE_SA=maelstromtf<unique> $0" >&2
    echo "  3. Free/student subs: confirm Storage is allowed in portal" >&2
    exit 1
  fi
fi

echo "==> Enabling blob versioning and soft delete"
az storage account blob-service-properties update \
  --account-name "$SA" \
  --resource-group "$RG" \
  "${az_common[@]}" \
  --enable-versioning true \
  --enable-delete-retention true \
  --delete-retention-days 30 \
  --output none

echo "==> Creating container: $CONTAINER"
az storage container create \
  --name "$CONTAINER" \
  --account-name "$SA" \
  --auth-mode login \
  --output none 2>/dev/null || true

echo ""
echo "Bootstrap complete. Backend settings for infra/terragrunt/root.hcl:"
echo "  resource_group_name  = \"$RG\""
echo "  storage_account_name = \"$SA\""
echo "  container_name       = \"$CONTAINER\""
echo ""
echo "If you used a custom storage account name, update infra/terragrunt/root.hcl to match."
echo ""
echo "Next:"
echo "  cd infra/terragrunt/dev"
echo "  cp terraform.tfvars.example terraform.tfvars"
echo "  terragrunt init"
echo "  terragrunt plan"
echo "  terragrunt apply"
