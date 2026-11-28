# OpenTofu or Terraform runs the provider tests. Override with TF=terraform.
TF ?= $(shell command -v tofu || command -v terraform)
TF_HOST ?= $(if $(findstring tofu,$(TF)),registry.opentofu.org,registry.terraform.io)

.PHONY: build install test testacc vet fmt

build:
	go build -o terraform-provider-dnskitchen .

install:
	go install .

vet:
	go vet ./...

fmt:
	gofmt -w .

# Runs every test against an in-memory fake of the dns.kitchen API. No API key needed.
test:
	TF_ACC_TERRAFORM_PATH=$(TF) TF_ACC_PROVIDER_HOST=$(TF_HOST) go test -count=1 ./...

# Runs the acceptance tests against the real API. Creates and deletes tfacc-* records.
# Needs DNSKITCHEN_API_KEY and DNSKITCHEN_TEST_ZONE.
testacc:
	TF_ACC=1 TF_ACC_TERRAFORM_PATH=$(TF) TF_ACC_PROVIDER_HOST=$(TF_HOST) go test -count=1 -v -run '^TestAcc' -timeout 20m ./internal/provider/
