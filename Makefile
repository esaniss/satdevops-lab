.PHONY: help up down images kind-load test lint ui-grafana ui-argocd ui-hubble chaos reset tf-plan tf-apply tf-destroy

help: ## list targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-14s %s\n",$$1,$$2}'

up: ## create the full local lab (needs REPO_URL=...)
	./scripts/bootstrap.sh

down: ## delete the local clusters
	kind delete cluster --name satdevops; kind delete cluster --name mesh-cloud; kind delete cluster --name mesh-ground; true

images: ## build app images locally
	docker build -t satdevops/telemetry-gateway:dev apps/telemetry-gateway
	docker build -t satdevops/sat-sim:dev apps/sat-sim

kind-load: ## load local images into kind
	kind load docker-image satdevops/telemetry-gateway:dev satdevops/sat-sim:dev --name satdevops

redeploy: images kind-load ## rebuild + restart the apps
	kubectl -n ground-segment rollout restart deploy/telemetry-gateway
	kubectl -n space-sim rollout restart deploy/sat-sim

test: ## unit tests
	cd apps/telemetry-gateway && go test ./...
	cd apps/sat-sim && python3 -m unittest -v

ui-grafana: ## Grafana on :3000 (admin/satdevops)
	kubectl -n observability port-forward svc/kube-prometheus-stack-grafana 3000:80
ui-argocd: ## ArgoCD on :8081
	kubectl -n argocd port-forward svc/argocd-server 8081:80
ui-hubble: ## Hubble UI
	cilium hubble ui

chaos: ## inject a random incident
	./scripts/chaos.sh random
reset: ## remove injected incidents
	./scripts/chaos.sh reset

tf-plan: ## terraform plan (GCP)
	cd terraform/gcp && terraform init && terraform plan -out tfplan
tf-apply: ## terraform apply (GCP) — costs money!
	cd terraform/gcp && terraform apply tfplan
tf-destroy: ## destroy GCP resources
	cd terraform/gcp && terraform destroy
