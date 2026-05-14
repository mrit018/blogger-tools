.PHONY: build run list create post clean \
	container-build container-list container-create \
	sa-list sa-create sa-post \
	compose-build compose compose-list compose-create \
	compose-sa-list compose-sa-create compose-sa-post

build:
	go build -o blogger-tool .

# ── OAuth (require browser once for token.json) ─────────────
list: token.json
	go run . -action list

create: token.json
	go run . -action create

post: token.json
	go run . -action post -source $(source)

# ── Service Account (no browser needed) ────────────────────
sa-list: service-account.json
	go run . -action list

sa-create: service-account.json
	go run . -action create

sa-post: service-account.json
	go run . -action post -source $(source)

# ── podman (direct) ─────────────────────────────────────────
container-build:
	podman build -t blogger-tool -f Containerfile .

container-list: token.json
	podman run --rm \
		-v $(CURDIR)/credentials.json:/credentials.json:ro \
		-v $(CURDIR)/token.json:/token.json \
		blogger-tool -action list

container-create: token.json
	podman run --rm \
		-v $(CURDIR)/credentials.json:/credentials.json:ro \
		-v $(CURDIR)/token.json:/token.json \
		blogger-tool -action create

container-sa-list: service-account.json
	podman run --rm \
		-v $(CURDIR)/service-account.json:/service-account.json:ro \
		blogger-tool -action list

container-sa-create: service-account.json
	podman run --rm \
		-v $(CURDIR)/service-account.json:/service-account.json:ro \
		blogger-tool -action create

container-sa-post: service-account.json
	podman run --rm \
		-v $(CURDIR)/service-account.json:/service-account.json:ro \
		blogger-tool -action post -source $(source)

# ── podman-compose ─────────────────────────────────────────
compose-build:
	podman-compose build

compose-list: credentials.json token.json
	podman-compose run --rm blogger -action list

compose-create: credentials.json token.json
	podman-compose run --rm blogger -action create

compose-sa-list: service-account.json
	podman-compose run --rm blogger-sa -action list

compose-sa-create: service-account.json
	podman-compose run --rm blogger-sa -action create

compose-sa-post: service-account.json
	podman-compose run --rm blogger-sa -action post -source $(source)

# ── helpers ────────────────────────────────────────────────
compose:
	@echo "Usage:"
	@echo "  OAuth:  make compose-list   | make compose-create"
	@echo "  SA:     make compose-sa-list | make compose-sa-create | make compose-sa-post source=<name>"

token.json:
	@echo "No token.json found. Run: go run . -action list  (then authorize in browser)"
	@exit 1

service-account.json:
	@echo "No service-account.json found."
	@echo "Create a Service Account in GCP Console and download the JSON key."
	@exit 1

clean:
	rm -f blogger-tool token.json
