---
name: docker
description: Docker build and compose guidance for coding agents.
version: 0.1.0
tags:
  - containers
  - devops
dependencies: []
---
## Docker

- Keep Dockerfiles reproducible, minimal, and cache-friendly.
- Pin base images by version or digest when stability matters; avoid floating tags such as `latest` for production images.
- Order Dockerfile steps from least-changing to most-changing so dependency layers can be reused effectively.
- Use `.dockerignore` to exclude build outputs, local caches, secrets, credentials, logs, and dependency directories that should not be copied into the image.
- Prefer multi-stage builds when compiling assets, bundling dependencies, or separating build-time tools from runtime images.
- Use a non-root runtime user for application containers unless the image has a documented reason to require root.
- Do not bake secrets, tokens, private keys, or environment-specific credentials into images. Pass them through environment variables, secret managers, or Compose/runtime configuration.
- Document required ports, volumes, health checks, environment variables, and external services near the relevant `compose.yml` or deployment file.
- When changing Dockerfiles or Compose files, validate the affected build or service startup path before considering the task complete.
- Keep Compose configuration suitable for local development unless the file is explicitly marked for production or CI use.
- Ask for approval before pulling or introducing a new external image, changing an image registry, or upgrading a base image across major versions. Reuse already-approved project images when possible.
