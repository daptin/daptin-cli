# Daptin CLI

CLI client for [Daptin](https://github.com/daptin/daptin) — the headless CMS and API server.

All Daptin entities are accessed uniformly via CRUD commands, and all Daptin actions can be executed uniformly via `execute`. Common workflows such as cloud storage and file asset uploads also have ergonomic wrapper commands.

## Discovery

The CLI is self-describing. Start with:

```bash
daptin-cli --help
daptin-cli list --help
daptin-cli execute --help
daptin-cli describe action --help
daptin-cli oauth --help
daptin-cli integration --help
daptin-cli llm --help
daptin-cli storage --help
daptin-cli asset --help
```

For any Daptin action, use `describe action` before `execute` to see whether the action needs an instance reference id and which input fields it accepts:

```bash
daptin-cli describe action integration install_integration
daptin-cli execute integration install_integration --reference-id <integration_reference_id>
```

## Install

### Homebrew (macOS / Linux)

```bash
brew install daptin/tap/daptin-cli
```

### Scoop (Windows)

```powershell
scoop bucket add daptin https://github.com/daptin/scoop-bucket
scoop install daptin-cli
```

### Debian / Ubuntu

Download the `.deb` from the [latest release](https://github.com/daptin/daptin-cli/releases/latest):

```bash
sudo dpkg -i daptin-cli_*.deb
```

### RPM (Fedora / RHEL)

```bash
sudo rpm -i daptin-cli_*.rpm
```

### Go

```bash
go install github.com/daptin/daptin-cli@latest
```

### Binary download

Grab a binary from the [releases page](https://github.com/daptin/daptin-cli/releases/latest) for linux, macOS, or Windows (amd64 / arm64).

## Quick Start

```bash
# Point to your Daptin server
daptin-cli context add myserver http://localhost:6336
daptin-cli context set myserver

# Sign in (signin is an action like any other)
daptin-cli execute user_account signin email=admin@example.com password=secret

# List tables
daptin-cli list --columns table_name,is_top_level world

# List rows
daptin-cli list --columns name,email --page-size 20 user_account

# Discover action requirements
daptin-cli describe action integration install_integration
```

## Context Management

Contexts store server endpoints and auth tokens in `~/.daptin/config.yaml`.

```bash
daptin-cli context add prod https://api.example.com
daptin-cli context add local http://localhost:6336
daptin-cli context set prod
daptin-cli context list
```

Override per-command with `--endpoint`:

```bash
daptin-cli --endpoint http://localhost:6336 list world
```

## CRUD

### List rows

```bash
daptin-cli list <entity> [flags]
```

Flags: `--columns`, `--page-size`, `--page`, `--sort`, `--filter`, `--include`

```bash
# List with column selection and pagination
daptin-cli list --columns table_name,reference_id --page-size 50 world

# Sort descending by created_at
daptin-cli list --sort -created_at --page-size 10 document

# Filter
daptin-cli list --filter name=administrators usergroup
daptin-cli list --filter "status is active" task
daptin-cli list --filter "table_name like %doc%" world
daptin-cli list --filter "name is admin;email contains example" user_account

# Include relations
daptin-cli list --include user_account_id document
```

### Get a single row

```bash
daptin-cli get <entity> <reference_id> [--columns col1,col2]
```

```bash
daptin-cli get world 019228bb-a7cd-773b-a465-c92d7c54d956
daptin-cli get --columns table_name,is_top_level world 019228bb-a7cd-773b-a465-c92d7c54d956
```

### Create, Update, Delete

```bash
# Create with key=value pairs
daptin-cli create document document_name=report.pdf document_extension=pdf

# Create with JSON
daptin-cli create document '{"document_name":"report.pdf","document_extension":"pdf"}'

# Create with a complete JSON:API payload, including required relationships
daptin-cli create mail_account '{"data":{"type":"mail_account","attributes":{"username":"probe@example.test"},"relationships":{"mail_server_id":{"data":{"type":"mail_server","id":"<mail_server_ref>"}}}}}'

# Read larger JSON payloads from a file or stdin
daptin-cli create asset --input-file ./asset.json
cat asset.json | daptin-cli create asset --input-stdin

# Update
daptin-cli update document <reference_id> document_name=updated.pdf
daptin-cli update document <reference_id> --input-file ./attributes.json

# Delete
daptin-cli delete document <reference_id>
```

`create` and `update` accept only one payload source at a time: positional
arguments, `--input-file`, or `--input-stdin`. File and stdin JSON input is
limited to 16 MiB.

### Traverse relationships

```bash
daptin-cli related <entity> <reference_id> <relation_column>
daptin-cli related document <ref_id> user_account_id

# Select a page, or fetch every page with a hard safety bound
daptin-cli related world <ref_id> usergroup_id --page-size 100 --page 2
daptin-cli related world <ref_id> usergroup_id --all --page-size 100 --max-pages 100

# Create or update one resource's grant with an explicit Viewer mask
daptin-cli --scoped-relationships relate document <document_ref> usergroup_id <group_ref> permission=49152

# Update an existing grant if its mask is still 49152
daptin-cli --scoped-relationships update-relation document <document_ref> usergroup_id <group_ref> permission=180224 expected_permission=49152

# Read the stored mask by matching relation_reference_id to the group reference
daptin-cli related document <document_ref> usergroup_id --columns relation_reference_id,permission
```

`related` displays a single related object as one row and a null relationship
as zero rows. JSON output is always an array. `--quiet` prints each target's
`reference_id` (falling back to the JSON:API `id`) and prints nothing for an
empty relationship. Pagination parameters are sent with the request, but
`--all` stops after a single object or null, even with `--page-size 1`.

Relationship attribute writes require Daptin **v0.13.79 or a compatible server**.
Enable `--scoped-relationships` after confirming server support. Attribute
writes target one link through the public relationship endpoint. For group
grants, `relate` creates the link with the supplied mask or updates an existing
link. `update-relation` requires an existing link. With `expected_permission`,
a missing link or a changed mask returns HTTP 409. Group masks accept Group
permission bits. Use `permission=0` to clear a grant while keeping the link,
or `unrelate` to remove it.

Identifier-only `relate` and `unrelate` use the server's regular relationship
operations without the flag. Use the explicit-mask form to create grants with
the intended permissions in a single request.

## Actions

All Daptin actions — built-in or custom — can be executed with `execute`.

```bash
daptin-cli execute <entity> <action_name> [key=val ...]
```

For nested or generated action attributes, pass one bounded JSON object directly,
from a file, or from stdin:

```bash
daptin-cli execute world my_action --input-json '{"options":{"mode":"safe"},"items":["one","two"]}'
daptin-cli execute world my_action --input-file ./request.json
cat request.json | daptin-cli execute world my_action --input-stdin
```

The JSON object contains the action attributes themselves; do not wrap it in an
HTTP `{"attributes": ...}` envelope. Positional arguments, `--input-json`,
`--input-file`, and `--input-stdin` are mutually exclusive. JSON flag, file, and
stdin input is limited to 16 MiB. `--input-stdin` cannot be combined with
`--interactive`, because both modes need stdin.

### Authentication

```bash
# Sign in
daptin-cli execute user_account signin email=admin@example.com password=secret

# Sign up
daptin-cli execute user_account signup name=Alice email=alice@example.com password=secret passwordConfirm=secret

# Sign in with 2FA
daptin-cli execute user_account verify_otp email=admin@example.com mobile_number=+1234567890 otp=123456
```

On successful signin, the token is automatically saved to the active context.

### Other actions

```bash
# Generate random data
daptin-cli execute world generate_random_data table_name=products count=100

# Export data
daptin-cli execute world export_data table_name=document format=json

# Upload file to cloud store
daptin-cli execute cloud_store upload_file --reference-id <store_id> path=/uploads

# Download system schema
daptin-cli execute world download_system_schema

# Upload a local file for an action field declared as file.*
daptin-cli execute world upload_system_schema schema_file=@daptin/schema.yaml
```

For action inputs whose type starts with `file.`, prefix the local path with `@`.
The CLI serializes that value as the file array Daptin actions expect.

### Interactive mode

Prompt for fields based on the action's InFields schema:

```bash
daptin-cli execute user_account signin --interactive
# > Email: admin@example.com
# > Password: ****
```

Password fields are automatically masked.

### Instance actions

For actions that require an entity instance, pass `--reference-id`:

```bash
daptin-cli execute cloud_store upload_file --reference-id <cloud_store_id> path=/docs
```

Use `describe action` when you are unsure:

```bash
daptin-cli describe action cloud_store upload_file
```

### Payment checkout actions

Daptin payment checkout is an application-defined action workflow, not a
provider-specific CLI subsystem. The commands below work only after the
application has installed compatible `api_plan`, `checkout_attempt`, and
checkout action definitions, such as Daptin's
[payment checkout example](https://github.com/daptin/daptin/tree/master/examples/payment-checkout).

List plans that remain available for new checkout attempts:

```bash
daptin-cli --output json list api_plan \
  --filter 'archived_at is empty' \
  --columns name,price_monthly_cents,currency,reference_id
```

Prepare an owned attempt and capture its server-returned reference:

```bash
ATTEMPT_ID=$(
  daptin-cli --output json execute api_plan prepare_checkout \
    --reference-id "$PLAN_REFERENCE_ID" |
  jq -r '.checkout_attempt_id'
)
```

Ask Daptin to create or recover the provider session, then use only the URL
returned by the action for browser navigation:

```bash
CHECKOUT_URL=$(
  daptin-cli --output json execute checkout_attempt begin_checkout \
    --reference-id "$ATTEMPT_ID" |
  jq -r '.checkout_url'
)
printf '%s\n' "$CHECKOUT_URL"
```

After the provider returns, have Daptin retrieve and verify provider state, then
read the durable attempt:

```bash
daptin-cli --output json execute checkout_attempt refresh_checkout \
  --reference-id "$ATTEMPT_ID"
daptin-cli --output json get checkout_attempt "$ATTEMPT_ID"
```

The CLI never accepts the provider secret, treats redirect parameters as proof
of payment, verifies payment locally, or creates `api_member` directly. Those
permission, credential, idempotency, verification, and transaction boundaries
remain owned by the installed Daptin actions. A denied action returns non-zero;
there is no provider or membership fallback. See the full
[Payments and Checkout guide](https://github.com/daptin/daptin/wiki/Payments-and-Checkout)
for the server-side contract and production considerations.

## Describe

### Table schema

```bash
daptin-cli describe table document
```

Shows columns (name + type) and available actions.

### Action schema

```bash
daptin-cli describe action document createDocument
```

Shows whether the action is instance-bound, whether `--reference-id` is required, the action's InFields, and an example `execute` command.

## Table Defaults

Use `table defaults` to inspect and update schema-level defaults before creating
rows in setup scripts:

```bash
daptin-cli table defaults get oauth_connect
daptin-cli table defaults set oauth_connect --permission 1618275
daptin-cli table defaults group add oauth_connect users --permission 1618275
daptin-cli table defaults ensure oauth_connect --permission 1618275 --group users:1618275
```

These commands update the table's `world_schema_json`; restart Daptin or run the
supported reload flow before relying on changed defaults in a long-running
server process.

## OAuth And Integrations

OAuth provider setup and OpenAPI integration workflows have first-class wrappers. The generic `create`, `list`, `describe action`, and `execute` commands still work, but these commands keep the common lifecycle discoverable and avoid passing large specs as shell arguments.

```bash
# Register a Daptin OAuth provider client app
export APP_CALLBACK_URL=https://app.example.com/auth/daptin/callback
daptin-cli oauth app register \
  --name "App Login" \
  --redirect-uri "$APP_CALLBACK_URL" \
  --scope openid \
  --scope profile \
  --scope email \
  --grant authorization_code \
  --grant refresh_token

# Inspect provider-side OAuth apps and rotate a confidential client secret
daptin-cli oauth app list
daptin-cli oauth app describe <client_id_or_reference_id>
daptin-cli oauth app rotate-secret <client_id_or_reference_id>

# Use the returned client_id/client_secret to configure Daptin self-login
export DAPTIN_BASE_URL=https://daptin.example.com
export DAPTIN_SELF_CLIENT_SECRET=...
daptin-cli oauth connect create daptin-login \
  --client-id <client_id> \
  --client-secret-env DAPTIN_SELF_CLIENT_SECRET \
  --auth-url "$DAPTIN_BASE_URL/oauth/authorize" \
  --token-url "$DAPTIN_BASE_URL/oauth/token" \
  --profile-url "$DAPTIN_BASE_URL/oauth/userinfo" \
  --scope openid,profile,email \
  --redirect-uri "$APP_CALLBACK_URL" \
  --profile-email-path email \
  --allow-login \
  --pkce \
  --access-type-offline \
  --update

# Create an OAuth connection without putting the client secret in shell history
export ASANA_CLIENT_SECRET=...
daptin-cli oauth connect create asana.com \
  --client-id "$ASANA_CLIENT_ID" \
  --client-secret-env ASANA_CLIENT_SECRET \
  --auth-url https://app.asana.com/-/oauth_authorize \
  --token-url https://app.asana.com/-/oauth_token \
  --profile-url https://app.asana.com/api/1.0/users/me \
  --scope default

# Start the browser OAuth flow and list token references after callback
daptin-cli oauth login-url asana.com
daptin-cli oauth tokens list --provider asana.com
```

Import large OpenAPI specs from files, URLs, or stdin:

```bash
daptin-cli integration validate-spec --spec-file ./provider.yaml

daptin-cli integration import \
  --provider asana.com \
  --spec-file ./asana_oas.yaml \
  --auth oauth2 \
  --oauth-connect asana.com \
  --update

daptin-cli integration install asana.com
```

Transport extensions can be patched during import for generated facade specs:

```bash
daptin-cli integration import \
  --provider linear.app \
  --spec-file ./linear-openapi.yaml \
  --auth custom_credentials \
  --auth-spec-file ./linear-auth.json \
  --set-operation-transport listIssues=graphql \
  --set-operation-upstream-path listIssues=/graphql \
  --set-graphql-document-file listIssues=./list_issues.graphql \
  --set-graphql-operation-name listIssues=ListIssues \
  --validate
```

For gRPC services without reflection, embed a descriptor set during import:

```bash
daptin-cli integration import \
  --provider grpc.example \
  --spec-file ./grpc-facade.yaml \
  --auth custom_credentials \
  --auth-spec-file ./grpc-auth.json \
  --set-operation-transport Search=grpc \
  --set-grpc-service Search=grpc.testing.SearchService \
  --set-grpc-method Search=Search \
  --grpc-descriptor-set Search=./search.protoset \
  --validate
```

The CLI can also invoke `protoc` with `--grpc-proto Search=./proto/search.proto`
and optional `--grpc-proto-path Search=./proto`; descriptor blobs are embedded
in the imported spec but hidden from normal discovery output.

Discover installed operations through Daptin's scoped integration discovery endpoints:

```bash
daptin-cli integration list
daptin-cli integration operations asana.com
daptin-cli integration operations asana.com --columns operation_id,method,path,transport
daptin-cli integration describe asana.com getWorkspaces
```

Execute provider-scoped operations:

```bash
daptin-cli integration execute asana.com getWorkspaces \
  --oauth-token-id <oauth_token_reference_id> \
  --input-json '{"opt_fields":["name"]}'

daptin-cli integration execute example.com listUsers \
  --credential-id <credential_reference_id> \
  limit=10

daptin-cli integration execute linear.app listIssues \
  --credential-id <credential_reference_id> \
  --input-json '{"first":2,"after":"cursor"}'

daptin-cli integration execute realtime.example wsSearch \
  --credential-id <credential_reference_id> \
  query=tickets

daptin-cli integration execute grpc.example Search \
  --credential-id <credential_reference_id> \
  query=daptin
```

`integration operations` and `integration describe` require Daptin versions with scoped discovery endpoints: `GET /integration/:provider/operations` and `GET /integration/:provider/operations/:operation`.

## LLM Gateway

Call Daptin's OpenAI-compatible gateway using the endpoint and bearer token in
the active CLI context. These commands call Daptin only; they do not accept
upstream provider URLs or provider API keys.

```bash
# Models the active account is allowed to execute
daptin-cli llm models

# Simple inputs
daptin-cli llm chat --model assistant --prompt "Hello"
daptin-cli llm responses --model assistant --input "Hello"
daptin-cli llm embeddings --model embedding-model --input "Hello"

# Complete request objects (maximum 16 MiB)
daptin-cli llm chat --model assistant --input-file request.json
cat request.json | daptin-cli llm responses --input-stdin
daptin-cli llm embeddings --input-json '{"model":"embedding-model","input":["one","two"]}'

# Streaming chat and Responses
daptin-cli llm chat --model assistant --prompt "Hello" --stream
daptin-cli llm responses --model assistant --input "Hello" --stream
```

`--input-json`, `--input-file`, and `--input-stdin` are mutually exclusive and
must contain a complete JSON object. `--model` may add a missing model to that
object, but a conflicting model is rejected. A request containing
`"stream":true` is streamed even without `--stream`.

With `--output json`, non-streaming responses are copied from the gateway
without reformatting. Streaming JSON output is JSON Lines: one canonical SSE
data object per line. Human chat and Responses output prints primary generated
text; human embeddings output summarizes vector indices and dimensions, so use
JSON output when consuming vectors in a script.

Model execute permission and metering are independent gates. An account can be
allowed to execute a model and still be denied by a plan quota. Quota denial is
reported as `402 insufficient_quota`; deployment/provider rate protection is
reported separately as `429 rate_limit_error`. Streaming failures carry these
codes inside SSE even though the stream's HTTP status has already been committed
as 200, and the CLI still exits non-zero.

## Storage

Cloud storage setup and common file operations are available through `storage`.

```bash
# Create a local store
daptin-cli storage add local-files \
  --type local \
  --store-provider local \
  --root-path /tmp/daptin-files

# Create an S3/MinIO-style store and linked credential
daptin-cli storage add minio \
  --type s3 \
  --provider Minio \
  --endpoint http://localhost:9000 \
  --access-key minioadmin \
  --secret-key minioadmin123 \
  --bucket daptin-test \
  --restart

# List and remove stores
daptin-cli storage list
daptin-cli storage remove minio
```

File operations use `store-name:/path` addressing:

```bash
daptin-cli storage mkdir local-files:/photos
daptin-cli storage upload local-files:/photos ./image.jpg
daptin-cli storage upload local-files:/site ./public --recursive
daptin-cli storage mv local-files:/photos/image.jpg local-files:/archive/image.jpg
daptin-cli storage rm local-files:/archive/image.jpg
```

Direct `storage ls` and `storage download` for `cloud_store` paths are intentionally not implemented as direct cloud-store commands because Daptin exposes those flows through site file actions and asset routes, not direct `cloud_store` actions.

## Asset Columns

Use `asset` for `file.*` columns on normal entity rows. These commands use Daptin's `/asset/...` routes.

```bash
daptin-cli asset upload product <product_reference_id> photo ./image.jpg
daptin-cli asset list product <product_reference_id> photo
```

## Health And Statistics

```bash
daptin-cli --config context.yaml health
daptin-cli --config context.yaml --output json statistics
```

`health` performs a minimal JSON:API readiness check. `statistics` requires an
authenticated context, disables HTTP body debug logging, and refuses to print
the entire response if it contains a secret-bearing field such as `cmdline`,
credentials, tokens, passwords, or connection strings.

## SMTP And IMAP Qualification

Mail commands connect directly to Daptin-owned SMTP and IMAP listeners. They
require an explicitly selected config containing an active saved context and do
not allow an `--endpoint` override. Listener checks do not authenticate or send
mail:

For normal-user delivery, configure Daptin's `mail`, `mail_account`, and
`mail_box` table `AccessGroups` for the users group and keep new row permissions
owner-scoped, as described in Daptin's Permissions wiki. SMTP and IMAP can be
healthy while delivery still fails if the recipient cannot create a `mail` row
or refer to its mailbox. Initial SMTP/IMAP listener changes require a Daptin
restart.

```bash
daptin-cli --config ./staging.yaml --output json mail smtp-check \
  --address mail.staging.example.com:465 --tls implicit \
  --server-name mail.staging.example.com --ca-file ./mail-ca.pem

daptin-cli --config ./staging.yaml --output json mail imap-check \
  --address mail.staging.example.com:993 --tls implicit \
  --server-name mail.staging.example.com --ca-file ./mail-ca.pem
```

`smtp-delivery-check` submits one fixed synthetic message. Its correlation ID
becomes the RFC Message-ID used by `imap-check` to prove mailbox visibility:

```bash
printf '%s' "$SMTP_PASSWORD" | daptin-cli --config ./staging.yaml --output json \
  mail smtp-delivery-check --address mail.staging.example.com:465 \
  --tls implicit --server-name mail.staging.example.com --ca-file ./mail-ca.pem \
  --username sender@staging.example.com --from sender@staging.example.com \
  --to receiver@staging.example.com --correlation-id probe-123 \
  --credential-stdin --yes

printf '%s' "$IMAP_PASSWORD" | daptin-cli --config ./staging.yaml --output json \
  mail imap-check --address mail.staging.example.com:993 --tls implicit \
  --server-name mail.staging.example.com --ca-file ./mail-ca.pem \
  --username receiver@staging.example.com --folder INBOX \
  --correlation-id probe-123 --credential-stdin
```

The complete journey accepts two passwords through bounded JSON on stdin or a
regular mode-0600 file:

```json
{"smtp_password":"sender-secret","imap_password":"recipient-secret"}
```

```bash
daptin-cli --config ./staging.yaml --output json mail qualify \
  --smtp-address mail.staging.example.com:465 --smtp-tls implicit \
  --imap-address mail.staging.example.com:993 --imap-tls implicit \
  --server-name mail.staging.example.com --ca-file ./mail-ca.pem \
  --smtp-username sender@staging.example.com \
  --imap-username receiver@staging.example.com \
  --from sender@staging.example.com --to receiver@staging.example.com \
  --folder INBOX --correlation-id probe-123 \
  --credentials-file ./mail-qualification.json --yes
```

Use `--dry-run` with a delivery command to verify TCP and TLS without reading
credentials, authenticating, or submitting a message. Mail output is a strict
whitelist and never includes passwords, account identities, addresses,
subjects, message bodies, UIDs, or raw protocol transcripts.

The IMAP check first uses `UID SEARCH HEADER Message-ID`. For Daptin releases
whose header search is broken, it falls back to fetching only the Message-ID
header from at most the newest 100 messages reported by the selected mailbox.
It never fetches a body or renders a UID.

## Output

Table (default) or JSON:

```bash
daptin-cli --output table list world
daptin-cli --output json list world
```

## Filter Syntax

Filters can use `key=value` shorthand or semicolon-separated `<column> <operator> <value>` expressions:

```bash
--filter "name=alice"
--filter "name is alice"
--filter "status is active;role is admin"
--filter "name like %ali%"
--filter "count more than 5"
--filter "active is true"
--filter "notes is empty"
```

Operators: `is`, `like`, `ilike`, `contains`, `neq`, `gt`, `lt`, `more than`, `less than`, `begins with`, `ends with`, `in`, `is true`, `is false`, `is empty`, `is not`, `fuzzy`

Use `%` wildcards with `like` for partial matching. Raw JSON is also accepted:

```bash
--filter '[{"column":"name","operator":"like","value":"%ali%"}]'
```

## Global Flags

```
--config FILE, -c    Config file (default: ~/.daptin/config.yaml)
--output, -o         Output format: table or json (default: table)
--endpoint           Server endpoint (default: http://localhost:6336)
--debug              Enable debug output
```

## WebSocket

Real-time pub/sub via Daptin's `/live` endpoint.

```bash
# Stream all events
daptin-cli ws listen

# Subscribe to topics
daptin-cli ws subscribe user_account
daptin-cli ws subscribe user_account document order

# Publish a message
daptin-cli ws publish chat-room-1 '{"text":"hello"}'

# Ping
daptin-cli ws ping

# Topic management
daptin-cli ws topic create chat-room-1
daptin-cli ws topic delete chat-room-1
daptin-cli ws topic permission chat-room-1
daptin-cli ws topic permission chat-room-1 --set 2097151

# Cross-node verification
daptin-cli ws verify --endpoints http://node1:6336,http://node2:6336
```

## Environment Variables

```
DAPTIN_CLI_CONFIG    Config file path
DAPTIN_ENDPOINT      Server endpoint
DAPTIN_CLI_OUTPUT    Output format
```

## E2E Tests

The regular Go test suite stays lightweight:

```bash
go test ./...
```

To run the real integration transport E2E, provide either `DAPTIN_BINARY` or a
local Daptin source checkout via `DAPTIN_SOURCE_DIR` (defaults to `../daptin`):

```bash
DAPTIN_SOURCE_DIR=../daptin ./scripts/integration-transport-e2e.sh
```

This starts a fresh Daptin process, local REST/GraphQL/WebSocket/gRPC upstreams,
and exercises the integration lifecycle using only `daptin-cli` commands.
