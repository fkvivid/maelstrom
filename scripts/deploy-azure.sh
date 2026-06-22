#!/usr/bin/env bash
set -euo pipefail

# Deploy maelstrom to AKS using the Azure kustomize overlay.
#
# Required env:
#   ACR_LOGIN_SERVER   e.g. maelstromdevacr.azurecr.io
#   AKS_NAME           e.g. maelstrom-dev-aks
#   AKS_RG             e.g. maelstrom-dev-rg
#   STORAGE_ACCOUNT    terraform output storage_account_name
#   STORAGE_KEY        terraform output storage_primary_access_key
#   INGRESS_HOST       e.g. app.example.com
#   IMAGE_TAG          default: latest

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TAG="${IMAGE_TAG:-latest}"

: "${ACR_LOGIN_SERVER:?}"
: "${AKS_NAME:?}"
: "${AKS_RG:?}"
: "${STORAGE_ACCOUNT:?}"
: "${STORAGE_KEY:?}"
: "${INGRESS_HOST:?}"

command -v kustomize >/dev/null || command -v kubectl >/dev/null || { echo "kustomize or kubectl required"; exit 1; }
KUSTOMIZE="${KUSTOMIZE:-kustomize}"
if ! command -v kustomize >/dev/null; then
  KUSTOMIZE="kubectl kustomize"
fi

az aks get-credentials --resource-group "$AKS_RG" --name "$AKS_NAME" --overwrite-existing

kubectl create namespace maelstrom --dry-run=client -o yaml | kubectl apply -f -

kubectl -n maelstrom create secret generic azure-file-secret \
  --from-literal=azurestorageaccountname="$STORAGE_ACCOUNT" \
  --from-literal=azurestorageaccountkey="$STORAGE_KEY" \
  --dry-run=client -o yaml | kubectl apply -f -

BUILD_DIR="$(mktemp -d)"
trap 'rm -rf "$BUILD_DIR"' EXIT
cp -R "$ROOT/k8s" "$BUILD_DIR/k8s"

cd "$BUILD_DIR/k8s/overlays/azure"
if command -v kustomize >/dev/null; then
  kustomize edit set image \
    "maelstrom-ingest=${ACR_LOGIN_SERVER}/maelstrom-ingest:${TAG}" \
    "maelstrom-transcode=${ACR_LOGIN_SERVER}/maelstrom-transcode:${TAG}" \
    "maelstrom-packager=${ACR_LOGIN_SERVER}/maelstrom-packager:${TAG}" \
    "maelstrom-web=${ACR_LOGIN_SERVER}/maelstrom-web:${TAG}"
  kustomize build . | \
    sed -e "s|REPLACE_RG#REPLACE_SA#hls|${AKS_RG}#${STORAGE_ACCOUNT}#hls|g" \
        -e "s|app.example.com|${INGRESS_HOST}|g" | \
    kubectl apply -f -
else
  kubectl kustomize . | \
    sed -e "s|REPLACE_RG#REPLACE_SA#hls|${AKS_RG}#${STORAGE_ACCOUNT}#hls|g" \
        -e "s|app.example.com|${INGRESS_HOST}|g" \
        -e "s|maelstromdevacr.azurecr.io|${ACR_LOGIN_SERVER}|g" | \
    kubectl apply -f -
fi

echo "Deployed. Player: https://${INGRESS_HOST}/"
echo "HLS: https://${INGRESS_HOST}/live/master.m3u8"
