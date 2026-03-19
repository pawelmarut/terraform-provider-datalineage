# Terraform Provider Datalineage

Terraform provider for Google Cloud Data Lineage config management.

## Current implementation

- Provider: `datalineage`
- Resource: `datalineage_config`
- Data source: `datalineage_config`
- Scope selection: exactly one of `organization`, `folder`, or `project`
- Ingestion fields: `ingestion.rules[*].integration_selector.integration` and `ingestion.rules[*].lineage_enablement.enabled`

## Prerequisites

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.25
- `make` (optional, for shortcuts in `GNUmakefile`)
- `gcloud` (optional, for acceptance tests)

## Clone and build

```bash
git clone <your-fork-or-repo-url>
cd terraform-provider-datalineage
go install .
```

`go install .` builds the provider binary and places it in your Go bin directory.

## Run the provider locally with Terraform (dev override)

This repository currently serves the provider address from `main.go` as:

- `registry.terraform.io/LegendPawel-Marut/datalineage`

To make Terraform use your local binary during development, configure a CLI `dev_overrides` entry.

### 1) Find your Go bin path

```bash
go env GOPATH
```

Expected binary path:

- Linux/macOS: `<GOPATH>/bin/terraform-provider-datalineage`
- Windows: `<GOPATH>\\bin\\terraform-provider-datalineage.exe`

### 2) Configure Terraform CLI config file

- Linux/macOS: `~/.terraformrc`
- Windows: `%APPDATA%\\terraform.rc`

Add:

```hcl
provider_installation {
  dev_overrides {
	"registry.terraform.io/LegendPawel-Marut/datalineage" = "<GOPATH>/bin"
  }

  direct {}
}
```

Use native path separators for your platform.

### 3) Use the provider in Terraform config

```hcl
terraform {
  required_providers {
	datalineage = {
	  source = "registry.terraform.io/LegendPawel-Marut/datalineage"
	}
  }
}

provider "datalineage" {
  access_token = var.gcp_access_token
}

resource "datalineage_config" "project_config" {
  project = "{project-id}"

  ingestion = {
	rules = [{
	  integration_selector = { integration = "DATAPROC" }
	  lineage_enablement   = { enabled = true }
	}]
  }
}

data "datalineage_config" "project_config" {
  project = "{project-id}"
}
```

### 4) Run Terraform

```bash
terraform init
terraform plan
```

When you change provider code, re-run `go install .` and run Terraform again.

## Authentication

Provider schema accepts:

- `access_token` (or `DATALINEAGE_ACCESS_TOKEN`)
- `credentials` (or `DATALINEAGE_CREDENTIALS`)

Current implementation sends API requests using `access_token`.

For local testing with `gcloud`:

```bash
gcloud auth application-default login
gcloud auth print-access-token
```

## Developer commands

Format:

```bash
make fmt
```

Unit tests:

```bash
make test
```

Acceptance tests:

```bash
make testacc
```

Generate docs and headers:

```bash
make generate
```

If `make` is unavailable, run commands directly from `GNUmakefile`.

## Docs and examples

- Resource schema docs: `docs/resources/config.md`
- Data source schema docs: `docs/data-sources/config.md`
- Example Terraform configs: `examples/`

## Repository layout

- `internal/provider/`: provider, resource, and data source logic
- `internal/client/`: Google Data Lineage API client
- `docs/`: generated provider docs
- `examples/`: sample Terraform configurations

