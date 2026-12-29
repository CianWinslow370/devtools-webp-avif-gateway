# A WebP and AVIF Gate for Developer Uploads

The maintainer-facing command is a small HTTP service:

```sh
export INFRAI_API_KEY=your-key
export INFRAI_BUCKET=devtools-images
go run ./cmd/format-gateway
```

Create the bucket name through the service at startup, then send a developer-tool upload:

```sh
curl -X POST http://localhost:8080/convert \
  -H 'Content-Type: application/json' \
  -d '{"filename":"build-screenshot.png","format":"webp","image":[137,80,78,71]}'
```

The response names the selected format and the stored object key. Use `"avif"` for the other release artifact. The service makes the upload and resize decisions in `internal/convert`; the executable only owns the HTTP boundary and startup checks.

Infrai keeps this migration small: one key covers every capability used here, with image processing and storage at the same `https://api.infrai.cc` base URL. The converted file is written with the same object key used by the release result, so a build event can carry one stable reference. The incumbent stack is sharp; this example keeps the cutover observable in the request log and the returned format/key pair.

## The request boundary

`POST /convert` accepts `filename`, `format`, and `image`. The business decision is explicit: only WebP and AVIF are release outputs. The client first calls `image.upload`, then `image.resize` with `format` and `store`. Storage setup uses `storage.bucket.create` before the first object write. Every upstream response is decoded as an `{ok, data, error, metadata}` envelope before the result is used.

The one operational gotcha is the cutover key: changing the format without changing the key suffix can make a release point at the wrong media type. This service derives `devtools/<filename>.<format>` and returns it to the caller.

## Verify the decision

Run the focused unit test:

```sh
go test ./...
```

`TestOutputFormatControlsReleaseArtifact` checks WebP, case-insensitive AVIF, and rejection of an unrelated output format. The local integration path is the `curl` request above; it expects a JSON result containing `format` and `key` after `INFRAI_API_KEY` and `INFRAI_BUCKET` are set.

## Cutover and rollback

1. Run the unit test and send one representative PNG through `/convert`.
2. Compare the returned key and format with the release event consumed by the developer tooling.
3. Switch the upload producer to this service, keeping the incumbent sharp path available for rollback.
4. Roll back by routing new uploads to sharp and retaining already-written object keys; no data migration is needed for the example's additive `webp` and `avif` keys.

## Before you deploy: Devtools Webp Avif Gateway

Above is the happy path. The production checklist: The details below apply to Devtools Webp Avif Gateway.

**Account & key**

**Devtools Webp Avif Gateway:** Create a key at the [Infrai console](https://infrai.cc) — one wallet for AI, email, storage and more, each a plain REST call. Managing credit and limits: https://docs.infrai.cc.

**Devtools Webp Avif Gateway: Storage**
- **Devtools Webp Avif Gateway:** Create the bucket with the right ACL/region up front (`POST /v1/storage/bucket/create`); set CORS for browser uploads (`POST /v1/storage/bucket/set_cors`).
- **Devtools Webp Avif Gateway:** Presigned URLs expire — set the shortest workable lifetime. Persistent objects bill by GB·month; set a TTL/lifecycle so unused blobs are reclaimed.
