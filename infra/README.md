# Azure infrastructure and deployment

> **Terragrunt + remote state:** see **[terragrunt/GUIDE.md](terragrunt/GUIDE.md)** for the full step-by-step (bootstrap → init → apply).

Terraform provisions the Azure footprint for Maelstrom:

| Resource | Purpose |
|----------|---------|
| Resource group | Container for all resources |
| Azure Container Registry | Docker images for ingest / transcode / packager / web |
| Storage account | Azure Files share `hls` (RWX volume on AKS) + `hls` blob container (future CDN origin) |
| AKS | Runs workloads from `k8s/overlays/azure` |
| Front Door (optional) | CDN in front of ingress — enable after hostname exists |

## Prerequisites

- [Azure CLI](https://learn.microsoft.com/cli/azure/install-azure-cli) (`az login`)
- [Terraform](https://www.terraform.io/downloads) >= 1.5
- [Terragrunt](https://terragrunt.gruntwork.io/docs/getting-started/install/) — **recommended** (remote state)
- [kubectl](https://kubernetes.io/docs/tasks/tools/) and [kustomize](https://kubectl.docs.kubernetes.io/installation/kustomize/)
- NGINX Ingress Controller on AKS (install separately)
- Optional: [cert-manager](https://cert-manager.io/) for TLS on ingress

## 1. Provision infrastructure

### Recommended — Terragrunt (remote state in Azure)

```bash
# One-time: create state storage account
./scripts/tf-bootstrap-backend.sh

cd infra/terragrunt/dev
cp terraform.tfvars.example terraform.tfvars
terragrunt init
terragrunt plan
terragrunt apply
```

Full guide: **[infra/terragrunt/GUIDE.md](terragrunt/GUIDE.md)**

### Alternative — Terraform directly (local state unless you add backend)

```bash
cd infra/environments/dev
cp terraform.tfvars.example terraform.tfvars
# edit terraform.tfvars

terraform init
terraform plan
terraform apply
```

### Outputs

```bash
# Terragrunt
cd infra/terragrunt/dev
terragrunt output acr_login_server

# Plain Terraform
cd infra/environments/dev
terraform output acr_login_server
```

## 2. Configure AKS

```bash
az aks get-credentials -g maelstrom-dev-rg -n maelstrom-dev-aks

# Ingress controller (if not installed)
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm upgrade --install ingress-nginx ingress-nginx/ingress-nginx \
  --namespace ingress-nginx --create-namespace
```

Point a DNS `A` record for `app.example.com` at the ingress public IP.

## 3. Build and push images

```bash
ACR=$(terraform output -raw acr_login_server)
az acr login --name $(terraform output -raw acr_name)

docker build -t $ACR/maelstrom-ingest:latest server/ingest
docker build -t $ACR/maelstrom-transcode:latest server/transcode
docker build -t $ACR/maelstrom-packager:latest server/packager
docker build -t $ACR/maelstrom-web:latest \
  --build-arg VITE_PLAYLIST_URL=https://app.example.com/live/master.m3u8 web/

docker push $ACR/maelstrom-ingest:latest
docker push $ACR/maelstrom-transcode:latest
docker push $ACR/maelstrom-packager:latest
docker push $ACR/maelstrom-web:latest
```

## 4. Deploy workloads

```bash
export ACR_LOGIN_SERVER=$(terraform output -raw acr_login_server)
export AKS_NAME=$(terraform output -raw aks_name)
export AKS_RG=$(terraform output -raw resource_group_name)
export STORAGE_ACCOUNT=$(terraform output -raw storage_account_name)
export STORAGE_KEY=$(terraform output -raw storage_primary_access_key)
export INGRESS_HOST=app.example.com
export IMAGE_TAG=latest

./scripts/deploy-azure.sh
```

RTMP ingest is exposed via `LoadBalancer` service — get the external IP:

```bash
kubectl -n maelstrom get svc ingest
```

OBS: `rtmp://<EXTERNAL-IP>:1935/live` key `stream`

## 5. Enable Front Door (optional)

After ingress works over HTTPS:

1. Set `enable_frontdoor = true` and `frontdoor_origin_host = "app.example.com"` in `terraform.tfvars`
2. `terraform apply`
3. CNAME your public domain to the `frontdoor_endpoint_hostname` output
4. Rebuild web image with `VITE_PLAYLIST_URL` pointing at the Front Door URL

## GitHub Actions

Configure repository **Variables**:

- `ACR_NAME`, `AKS_NAME`, `AKS_RG`, `INGRESS_HOST`

Configure **Secrets** (OIDC recommended):

- `AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, `AZURE_SUBSCRIPTION_ID`
- `STORAGE_ACCOUNT`, `STORAGE_KEY`

Run workflow: **Actions → Azure Deploy**

## Cost note

Default `Standard_D4s_v7` × 2 nodes is suitable for 4-rung FFmpeg. Scale down `aks_vm_size` / `aks_node_count` in `terraform.tfvars` for dev experiments.
