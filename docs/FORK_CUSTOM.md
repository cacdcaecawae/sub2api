# Fork Deployment and Usage Guide

This fork is based on upstream `Sub2API v0.1.112` and adds a self-service API key usage workflow.

## Included customizations

- Public self-service page at `/key-usage`
- `/v1/usage` returns:
  - API key metadata
  - recent request logs
  - model stats
- Saved API keys in browser local storage for quick re-query
- `Use Key` and `Import to CCS` actions on the self-service page
- `/v1/usage` does not update `last_used_at`
- Expiry display uses natural-day wording and shows time to the minute

## End-user usage

Users can open:

- `https://YOUR_DOMAIN/key-usage`

Typical flow:

1. Paste an API key
2. Click `Query`
3. Review quota, model stats, and recent request logs
4. Use `Use Key` to open the built-in usage/tutorial dialog
5. Use `Import to CCS` to generate the CCS deep link

Notes:

- Saved keys are stored only in the current browser
- The page uses `/v1/usage` on the same service; no separate port is required

## Deployment

This fork should be deployed as a custom image. Do not rely on the admin panel one-click update for this fork, because it will overwrite custom code with upstream release binaries.

Recommended process:

1. Build the image outside the production server when possible
2. Push or copy the image to the production server
3. Update the deployment image tag
4. Recreate the `sub2api` container

Example build:

```bash
docker build \
  --build-arg VERSION=0.1.112 \
  --build-arg COMMIT=f9f57e95 \
  -t your-registry/sub2api:key-usage-0.1.112 .
```

Example deployment with Docker Compose:

```bash
# edit deploy/docker-compose.yml or your server compose file
image: your-registry/sub2api:key-usage-0.1.112

docker compose up -d sub2api
```

## Maintenance

Recommended long-term workflow:

1. Keep `upstream` pointed at `Wei-Shaw/sub2api`
2. Keep `origin` pointed at your fork
3. Rebase or merge from upstream release tags into your custom branch
4. Resolve conflicts in the custom files
5. Rebuild the custom image
6. Deploy by replacing the container image

Suggested custom files to watch during upstream upgrades:

- `backend/internal/handler/gateway_handler.go`
- `backend/internal/server/middleware/api_key_auth.go`
- `backend/internal/server/middleware/api_key_auth_test.go`
- `backend/internal/handler/gateway_handler_usage_test.go`
- `frontend/src/views/KeyUsageView.vue`
- `frontend/src/composables/useSavedApiKeys.ts`
- `frontend/src/composables/__tests__/useSavedApiKeys.spec.ts`
- `frontend/src/i18n/locales/en.ts`
- `frontend/src/i18n/locales/zh.ts`

## Operational note

For low-memory servers, avoid running heavy `docker build` or test containers directly on the production host. Build externally and use the production host only for pulling images and restarting containers.
