<div align="center">

# 🌀 Maelstrom

### A self-hosted, low-latency live streaming platform — one broadcaster, unlimited viewers.

*Twitch-style architecture for a single streamer: multi-region CDN, adaptive bitrate (ABR) encoding, and sub-3s glass-to-glass latency.*

[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Terraform](https://img.shields.io/badge/Terraform-1.9-7B42BC?logo=terraform&logoColor=white)](https://www.terraform.io)
[![Terragrunt](https://img.shields.io/badge/Terragrunt-0.67-2E6DA4)](https://terragrunt.gruntwork.io)
[![Azure](https://img.shields.io/badge/Azure-AKS-0078D4?logo=microsoftazure&logoColor=white)](https://azure.microsoft.com)
[![React](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![License](https://img.shields.io/badge/license-MIT-1A3C5E)](LICENSE)

</div>

---

## Overview

**Maelstrom** is a production-grade live streaming platform built to serve a single broadcaster to a large, geographically distributed audience. It mirrors the core delivery architecture of Twitch — ingest, transcode to multiple renditions, package, and distribute over a multi-region CDN — while deliberately staying lean: no authentication, no chat, no social graph. Just glass-to-glass video delivery done well.

The design goal is to demonstrate the four properties that matter most in real-world video infrastructure:

| Property | How it's achieved |
|---|---|
| **Low latency** | LL-HLS packaging with partial segments; ~2–3s glass-to-glass |
| **High availability** | Multi-region AKS, active-active ingest failover, health-gated routing |
| **Global reach** | Azure Front Door + Azure CDN with regional edge caching |
| **Adaptive quality** | Per-title ladder, multi-resolution ABR transcode (1080p/720p/480p/360p) |

---

## Architecture

```
                            ┌──────────────────┐
        OBS / FFmpeg ──────▶│   Ingest (RTMP)  │  Go ingest service
        (broadcaster)       │  active-active   │  on AKS, 2 regions
                            └────────┬─────────┘
                                     │ raw stream
                                     ▼
                            ┌──────────────────┐
                            │  Transcode tier  │  FFmpeg workers,
                            │  ABR ladder      │  HPA-scaled on AKS
                            └────────┬─────────┘
                                     │ HLS renditions (.m3u8 / .ts / .m4s)
                                     ▼
                            ┌──────────────────┐
                            │  Origin / Pkgr   │  Go packager + object
                            │  LL-HLS output   │  storage (Azure Blob)
                            └────────┬─────────┘
                                     │
                            ┌────────▼─────────┐
                            │  Azure Front Door │  Global anycast,
                            │  + Azure CDN      │  multi-region cache
                            └────────┬─────────┘
                                     │
                        ┌────────────┼────────────┐
                        ▼            ▼            ▼
                     Viewer       Viewer       Viewer
                  (Vite/React player, hls.js)
```

### Components

- **Ingest service (Go)** — Accepts RTMP from OBS/FFmpeg, validates the stream key, forwards to the transcode tier. Deployed active-active across two Azure regions with health-gated failover.
- **Transcode tier (Go + FFmpeg)** — Generates the adaptive bitrate ladder. Horizontally autoscaled via the Kubernetes HPA based on CPU and queue depth.
- **Packager / Origin (Go)** — Produces LL-HLS playlists with partial segments, writes to Azure Blob Storage as the durable origin.
- **Edge (Azure Front Door + CDN)** — Global anycast entry point, caches segments at the edge, routes viewers to the healthy region.
- **Player (Vite + React + TypeScript)** — Lightweight web player built on `hls.js` with quality selection, latency stats, and an auto-reconnect path.

---

## Tech Stack

| Layer | Technology |
|---|---|
| **Backend services** | Go 1.23 |
| **Video processing** | FFmpeg (LL-HLS, H.264 ABR ladder) |
| **Infrastructure as Code** | Terraform + Terragrunt |
| **Cloud** | Azure (AKS, Blob Storage, Front Door, CDN, Container Registry) |
| **Orchestration** | Azure Kubernetes Service (AKS), HPA |
| **CI/CD** | Azure DevOps Pipelines |
| **Frontend** | Vite + React 18 + TypeScript, hls.js |
| **Observability** | Prometheus + Grafana, Azure Monitor |

---

## Repository Structure

```
maelstrom/
├── services/
│   ├── ingest/            # Go RTMP ingest service
│   ├── transcode/         # Go orchestrator wrapping FFmpeg ABR workers
│   └── packager/          # Go LL-HLS packager + origin writer
├── web/                   # Vite + React + TS player
├── infra/
│   ├── terragrunt/        # Per-region, per-env Terragrunt configs
│   │   ├── eastus/
│   │   └── westeurope/
│   └── modules/           # Reusable Terraform modules
│       ├── aks/
│       ├── frontdoor/
│       ├── cdn/
│       ├── storage/
│       └── acr/
├── k8s/                   # Kubernetes manifests / Helm charts
│   ├── ingest/
│   ├── transcode/
│   └── packager/
├── pipelines/             # Azure DevOps YAML pipelines
└── README.md
```

---

## Adaptive Bitrate Ladder

| Rendition | Resolution | Bitrate | Profile |
|---|---|---|---|
| 1080p | 1920×1080 | 6000 kbps | High |
| 720p | 1280×720 | 3000 kbps | Main |
| 480p | 854×480 | 1500 kbps | Main |
| 360p | 640×360 | 800 kbps | Baseline |

The packager exposes a master playlist (`master.m3u8`); `hls.js` selects the rendition based on the viewer's available bandwidth.

---

## Getting Started

### Prerequisites

- Go 1.23+
- Node.js 20+ and pnpm
- FFmpeg 6+
- Terraform 1.9+ and Terragrunt 0.67+
- An Azure subscription and the Azure CLI (`az`)
- `kubectl` and Helm

### Local development

```bash
# 1. Clone
git clone https://github.com/fkvivid/maelstrom.git
cd maelstrom

# 2. Run the backend services
cd services/ingest && go run ./...      # RTMP ingest on :1935
cd services/transcode && go run ./...   # transcode orchestrator
cd services/packager && go run ./...    # LL-HLS packager on :8080

# 3. Run the web player
cd web && pnpm install && pnpm dev      # http://localhost:5173
```

### Push a test stream

```bash
ffmpeg -re -i sample.mp4 -c:v libx264 -preset veryfast \
  -c:a aac -ac 2 -ar 48000 -f flv rtmp://localhost:1935/live/stream
```

Open the player at `http://localhost:5173` to watch.

---

## Deploying to Azure

Infrastructure is provisioned with Terragrunt, which keeps Terraform configs DRY across regions and environments.

```bash
# Provision a region (e.g. East US)
cd infra/terragrunt/eastus
terragrunt run-all init
terragrunt run-all plan
terragrunt run-all apply
```

This stands up, per region: an AKS cluster, Azure Container Registry, Blob Storage origin, and wires them behind a global Azure Front Door + CDN profile.

```bash
# Deploy workloads
az aks get-credentials --resource-group maelstrom-eastus --name maelstrom-aks-eastus
helm upgrade --install maelstrom ./k8s --namespace maelstrom --create-namespace
```

CI/CD is handled by **Azure DevOps Pipelines** (`pipelines/`): build → test → push image to ACR → `terragrunt apply` → rolling deploy to AKS.

---

## Reliability & Scaling Design

- **Multi-region active-active.** Ingest and delivery run in two Azure regions; Front Door routes viewers to the healthy, lowest-latency region and fails over automatically.
- **Autoscaling.** The transcode tier scales horizontally on CPU and queue depth via the HPA; AKS cluster autoscaler adds nodes under load.
- **Edge caching.** Video segments are immutable and cached aggressively at the CDN edge; only playlists carry short TTLs, so a large viewer count produces minimal origin load.
- **Graceful degradation.** If a rendition's transcode worker fails, the player drops to a lower rung of the ladder rather than stalling.

---

## Roadmap

- [ ] WebRTC sub-second mode for the lowest-latency viewers
- [ ] SRT ingest as an RTMP alternative
- [ ] Per-title encoding (VMAF-driven bitrate optimization)
- [ ] Recording / VOD with on-demand HLS
- [ ] Synthetic viewer load testing harness

---

## License

MIT © [fkvivid](https://github.com/fkvivid)
