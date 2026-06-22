<div align="center">

# 🌀 Maelstrom

### A self-hosted live streaming platform — one broadcaster, unlimited viewers.

*Twitch-style pipeline: RTMP ingest → FFmpeg ABR transcode → HLS origin → web player.*

[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![License](https://img.shields.io/badge/license-MIT-1A3C5E)](LICENSE)

</div>

---

## Overview

**Maelstrom** ingests a single live RTMP stream, transcodes it to an adaptive bitrate (ABR) HLS ladder, and serves it to browsers via `hls.js`. No auth, no chat — just video delivery.

| Property | Status today |
|---|---|
| **ABR delivery** | 4 renditions (1080p → 360p), `hls.js` quality selector |
| **Low latency** | ~3–8 s glass-to-glass (1 s HLS segments, live-edge player sync) |
| **Local dev** | Docker Compose — one command |
| **Kubernetes** | Manifests in `k8s/` (local + Azure overlays) |
| **Cloud / CDN** | Terraform Azure stack + optional Front Door (`infra/`) |

---

## Architecture (implemented)

```
OBS / FFmpeg ──RTMP/TCP──▶ Ingest (Go) ──HTTP──▶ Transcode (Go + FFmpeg)
                              │                        │
                              │    pub/sub relay       │ writes HLS
                              └──────────┬─────────────┘
                                         ▼
                                   /data/hls/
                                         │
                              Packager (Go HTTP origin)
                                         │
                              Web player (React + hls.js)
```

- **Ingest** — RTMP on `:1935`, stream-key check, pub/sub relay (FFmpeg can play while OBS publishes), notifies transcode on publish.
- **Transcode** — FFmpeg `filter_complex` ladder → `master.m3u8` + `.ts` segments.
- **Packager** — Serves HLS from shared volume with correct MIME types, cache headers, and CORS.
- **Web** — Single-page viewer at `/` with quality picker and latency badge.

---

## Repository structure

```
maelstrom/
├── server/
│   ├── ingest/          # RTMP ingest
│   ├── transcode/       # FFmpeg orchestrator
│   └── packager/        # HLS HTTP origin
├── web/                 # Vite + React player
├── k8s/
│   ├── base/            # Shared manifests
│   └── overlays/
│       ├── local/       # kind / dev cluster
│       └── azure/       # AKS + Azure Files + ACR images
├── infra/               # Terraform + Terragrunt (Azure)
│   ├── modules/
│   ├── environments/dev/
│   └── terragrunt/
├── scripts/deploy-azure.sh
├── .github/workflows/azure-deploy.yml
├── docker-compose.yml
├── Makefile
└── README.md
```

---

## Adaptive bitrate ladder

| Rendition | Resolution | Bitrate | Profile |
|---|---|---|---|
| 1080p | 1920×1080 | 6000 kbps | High |
| 720p | 1280×720 | 3000 kbps | Main |
| 480p | 854×480 | 1500 kbps | Main |
| 360p | 640×360 | 800 kbps | Baseline |

FFmpeg writes `master.m3u8`; the player selects a rung automatically or manually.

---

## Quick start (Docker)

### Prerequisites

- Docker Desktop (or Docker Engine + Compose v2)
- OBS or FFmpeg to publish a test stream

### Run the stack

```bash
git clone https://github.com/fkvivid/maelstrom.git
cd maelstrom
make up          # or: docker compose up --build -d
make health      # optional smoke check
```

| Service | URL |
|---|---|
| **Player** | http://localhost:5173 |
| **HLS origin** | http://localhost:8080/live/master.m3u8 |
| **RTMP ingest** | `rtmp://localhost:1935/live` — key: `stream` |

### Publish a stream

**OBS:** Server `rtmp://localhost:1935/live`, Stream key `stream`

**FFmpeg:**

```bash
ffmpeg -re -i sample.mp4 -c:v libx264 -preset veryfast -tune zerolatency -g 30 \
  -c:a aac -ac 2 -ar 48000 -f flv rtmp://localhost:1935/live/stream
```

Or loop a file: `make stream-test SAMPLE=sample.mp4`

### Stop

```bash
make down        # docker compose down
make clean       # also removes the HLS volume
```

---

## Native development (without Docker)

Run each service in its own terminal (requires Go 1.23+, FFmpeg 6+, Node 20+):

```bash
make dev-packager    # :8080
make dev-transcode   # :8081
make dev-ingest      # :1935
make dev-web         # :5173 (Vite)
```

Copy `.env.example` to `.env` if you need custom paths. HLS output defaults to `server/data/hls/`.

---

## Configuration

See `.env.example` for all environment variables. Key values:

| Variable | Default | Service |
|---|---|---|
| `STREAM_KEY` | `stream` | ingest |
| `TRANSCODE_URL` | `http://localhost:8081` | ingest → transcode |
| `HLS_OUTPUT_DIR` | `server/data/hls` | transcode, packager |
| `VITE_PLAYLIST_URL` | `http://localhost:8080/live/master.m3u8` | web (build-time) |

---

## Kubernetes (local)

```bash
make k8s-load
make k8s-apply    # uses k8s/overlays/local
```

## Deploying to Azure

Full guides:

- **[infra/terragrunt/GUIDE.md](infra/terragrunt/GUIDE.md)** — Terragrunt + remote backend (recommended)
- **[infra/README.md](infra/README.md)** — AKS deploy, images, ingress

Quick start:

```bash
make tf-bootstrap
cd infra/terragrunt/dev && cp terraform.tfvars.example terraform.tfvars
make tg-init && make tg-apply
```

GitHub Actions workflow `.github/workflows/azure-deploy.yml` automates build → ACR → AKS when repository variables/secrets are configured.

---

## Roadmap

- [x] Azure infra (Terraform, AKS, ACR, Storage, optional Front Door)
- [x] GitHub Actions deploy to AKS
- [ ] Packager upload to Blob + CDN-only origin
- [ ] LL-HLS / partial segments for sub-3 s latency
- [ ] SRT ingest as an RTMP alternative
- [ ] Recording / VOD
- [ ] Synthetic viewer load testing

---

## License

MIT © [fkvivid](https://github.com/fkvivid)
