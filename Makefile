.PHONY: up down logs build ps health dev-web stream-test clean

# Docker (recommended)
up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

build:
	docker compose build

ps:
	docker compose ps

health:
	@curl -sf http://localhost:9090/health && echo " ingest"
	@curl -sf http://localhost:8080/health && echo " packager"
	@curl -sf -o /dev/null -w "web %{http_code}\n" http://localhost:5173/

clean:
	docker compose down -v

k8s-load:
	docker compose build
	kind load docker-image maelstrom-ingest:latest maelstrom-transcode:latest \
		maelstrom-packager:latest maelstrom-web:latest

k8s-apply:
	kubectl apply -k k8s/overlays/local

k8s-delete:
	kubectl delete -k k8s/overlays/local --ignore-not-found

# Azure (after terraform apply — see infra/README.md and infra/terragrunt/GUIDE.md)
tf-bootstrap:
	chmod +x scripts/tf-bootstrap-backend.sh
	./scripts/tf-bootstrap-backend.sh

tg-init:
	cd infra/terragrunt/dev && terragrunt init

tg-plan:
	cd infra/terragrunt/dev && terragrunt plan

tg-apply:
	cd infra/terragrunt/dev && terragrunt apply

tg-output:
	cd infra/terragrunt/dev && terragrunt output

tg-destroy:
	cd infra/terragrunt/dev && terragrunt destroy

tf-init:
	cd infra/environments/dev && terraform init

tf-plan:
	cd infra/environments/dev && terraform plan

tf-apply:
	cd infra/environments/dev && terraform apply

azure-deploy:
	./scripts/deploy-azure.sh

# Native dev (run each in a separate terminal)
dev-ingest:
	cd server/ingest && go run .

dev-transcode:
	cd server/transcode && go run .

dev-packager:
	cd server/packager && go run .

dev-web:
	cd web && npm run dev

# Push a test loop to local RTMP ingest
stream-test:
	ffmpeg -re -stream_loop -1 -i $${SAMPLE:-sample.mp4} \
		-c:v libx264 -preset veryfast -tune zerolatency -g 30 \
		-c:a aac -ac 2 -ar 48000 \
		-f flv rtmp://localhost:1935/live/stream
