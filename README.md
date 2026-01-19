# X-Line Search API

A Go-based search API that combines semantic vector search with SQL filtering, using Qwen AI for intent analysis and embeddings.

## Features

- **Hybrid Search**: Combines semantic vector similarity with PostgreSQL SQL filters.
- **Intent Analysis**: Uses Qwen AI to extract search terms and filters from natural language queries (English, Mongolian, Chinese).
- **Multi-Tenancy**: Built-in support for `tenant_id`, `store_id`, and `external_id`.
- **Deduplication**: Ingestion process handles upserts based on unique identifiers.

## Getting Started

### Prerequisites

- Docker and Docker Compose
- PostgreSQL (with pgvector)
- Aliyun/Qwen API Key

### Configuration

Copy `.env.example` to `.env` and fill in your credentials:

```bash
cp .env.example .env
```

### Running Locally

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`.

## CI/CD and Docker Publishing

This project uses GitHub Actions to automatically build and publish Docker images to the GitHub Container Registry (GHCR).

### Workflow Details

- **Trigger**: Every push to the `main` branch or when a new tag (e.g., `v1.0.0`) is pushed.
- **Registry**: `ghcr.io`
- **Image Name**: `ghcr.io/cia-mn/xline-rag`

### Setup Instructions

To ensure the workflow works correctly, verify the following in your GitHub repository settings:

1. **Actions Permissions**: Go to `Settings > Actions > General` and ensure "Allow all actions and reusable workflows" is selected.
2. **Workflow Permissions**: In the same section, ensure "Read and write permissions" are selected for the `GITHUB_TOKEN`.
3. **Packages Permissions**: Once the first image is published, go to the "Packages" tab on your GitHub profile/org, find `xline-rag`, go to `Settings`, and ensure the repository has "Write" access to the package.

### Using the Docker Image

You can pull the latest image using:

```bash
docker pull ghcr.io/cia-mn/xline-rag:main
```

Or a specific version:

```bash
docker pull ghcr.io/cia-mn/xline-rag:v1.0.0
```

## API Documentation

- `POST /v1/ingest`: Ingest metadata and generate vector embeddings.
- `POST /v1/search`: Perform a hybrid search using natural language.

Refer to `postman_collection.json` for example requests.
