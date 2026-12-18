GOMOD=$(shell test -f "go.work" && echo "readonly" || echo "vendor")
LDFLAGS=-s -w

CWD=$(shell pwd)

PMTILES_DATABASE=pmtiles://?tiles=file://$(CWD)/spatial/pmtiles/fixtures&database=sf&zoom=13&enable-cache=true&layer=whosonfirst
INITIAL_VIEW=-122.384292,37.621131,13

pip:
	go run -tags sqlite,pmtiles,sqlite3,modernc -mod $(GOMOD) \
		cmd/wof-spatial-pip/main.go \
		-spatial-database-uri "$(PMTILES_DATABASE)" \
		-latitude 37.784827 \
		-longitude -122.727802 \
		-verbose

TAGS=null

vuln:
	govulncheck -show verbose ./...

test:
	go test -tags sqlite,pmtiles,sqlite3 -v ./...

FUZZTIME=30s

# go test accepts only one -fuzz target per invocation.
# Usage: make fuzz FUZZTIME=2m
fuzz:
	go test -mod $(GOMOD) -run '^$$' -fuzz '^FuzzParseURI$$' -fuzztime $(FUZZTIME) ./uri
	go test -mod $(GOMOD) -run '^$$' -fuzz '^FuzzId2RelPath$$' -fuzztime $(FUZZTIME) ./uri
	go test -mod $(GOMOD) -run '^$$' -fuzz '^FuzzFormatBytes$$' -fuzztime $(FUZZTIME) ./format
	go test -mod $(GOMOD) -run '^$$' -fuzz '^FuzzExport$$' -fuzztime $(FUZZTIME) ./export

cli:
	@make cli-wof
	@make cli-spelunker
	@make cli-concordances
	@make cli-database
	@make cli-derivatives
	@make cli-edtf
	@make cli-export
	@make cli-fetch
	@make cli-findingaids
	@make cli-format
	@make cli-iterate
	@make cli-names
	@make cli-parquet
	@make cli-placetypes
	@make cli-properties
	@make cli-spr
	@make cli-spatial
	@make cli-travel
	@make cli-validate

spec:
	@make spec-placetypes

wasmjs:
	@make wasmjs-format
	@make wasmjs-placetypes
	@make wasmjs-validate

cli-wof:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof cmd/wof/main.go

cli-spelunker:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spelunker-httpd cmd/wof-spelunker-httpd/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spelunker-index cmd/wof-spelunker-index/main.go

cli-concordances:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-concordances-keys cmd/wof-concordances-keys/main.go

cli-edtf:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-edtf-find-invalid cmd/wof-edtf-find-invalid/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-edtf-update-unknown-uncertain cmd/wof-edtf-update-unknown-uncertain/main.go

cli-export:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-export cmd/wof-export/main.go

cli-fetch:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-fetch-records cmd/wof-fetch-records/main.go

cli-format:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-format ./cmd/wof-format/main.go

cli-travel:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-travel-id cmd/wof-travel-id/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-travel-belongsto cmd/wof-travel-belongsto/main.go

cli-derivatives:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-derivatives-server cmd/wof-derivatives-server/main.go

cli-iterate:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-iterate-count cmd/wof-iterate-count/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-iterate-emit cmd/wof-iterate-emit/main.go

cli-database:
	@make cli-database-sql
	@make cli-database-opensearch

cli-database-sql:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-sql-create cmd/wof-sql-create/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-sql-index cmd/wof-sql-index/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-sql-prune cmd/wof-sql-prune/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags $(TAGS) -o bin/wof-sql-iterwriter cmd/wof-sql-iterwriter/main.go

cli-database-opensearch:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-index cmd/wof-opensearch-index/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-query cmd/wof-opensearch-query/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-create-index cmd/wof-opensearch-create-index/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-delete-index cmd/wof-opensearch-delete-index/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-put-mapping cmd/wof-opensearch-put-mapping/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-get-mapping cmd/wof-opensearch-get-mapping/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-put-settings cmd/wof-opensearch-put-settings/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-list-indices cmd/wof-opensearch-list-indices/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-opensearch-indices-stats cmd/wof-opensearch-indices-stats/main.go

cli-findingaids:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-populate cmd/wof-findingaid-populate/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-sources cmd/wof-findingaid-sources/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-csv2sql cmd/wof-findingaid-csv2sql/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-csv2docstore cmd/wof-findingaid-csv2docstore/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-create-dynamodb-tables cmd/wof-findingaid-create-dynamodb-tables/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-create-dynamodb-import cmd/wof-findingaid-create-dynamodb-import/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-resolverd cmd/wof-findingaid-resolverd/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-findingaid-resolve cmd/wof-findingaid-resolve/main.go


cli-names:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-names-parse cmd/wof-names-parse/main.go

cli-parquet:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-parquet-write cmd/wof-parquet-write/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-parquet-export cmd/wof-parquet-export/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-parquet-find cmd/wof-parquet-find/main.go

cli-placetypes:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-placetypes-ancestors cmd/wof-placetypes-ancestors/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-placetypes-children cmd/wof-placetypes-children/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-placetypes-descendants cmd/wof-placetypes-descendants/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-placetypes cmd/wof-placetypes/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-placetypes-is-valid cmd/wof-placetypes-is-valid/main.go

cli-properties:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-properties-report cmd/wof-properties-report/main.go
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-properties-index cmd/wof-properties-index/main.go

cli-spr:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spr-as-geojson cmd/wof-spr-as-geojson/main.go

cli-spatial-sqlite:
	@make cli-spatial-sqlite-sqlite3

cli-spatial-sqlite-sqlite3:
	@make cli-spatial TAGS=sqlite,sqlite3

cli-spatial-sqlite-modernc:
	@make cli-spatial TAGS=sqlite,modernc

cli-spatial-pmtiles:
	@make cli-spatial-pmtiles-sqlite3

cli-spatial-pmtiles-sqlite3:
	@make cli-spatial TAGS=sqlite,sqlite3 

cli-spatial-pmtiles-modernc:
	@make cli-spatial TAGS=sqlite,modernc 

cli-spatial-all:
	@make cli-spatial TAGS=sqlite,pmtiles,sqlite3,modernc

cli-spatial:
	go build -tags=$(TAGS) -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spatial-grpc-client cmd/wof-spatial-grpc-client/main.go
	go build -tags=$(TAGS) -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spatial-grpc-server cmd/wof-spatial-grpc-server/main.go
	go build -tags=$(TAGS) -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spatial-http-server cmd/wof-spatial-http-server/main.go
	go build -tags=$(TAGS) -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spatial-intersects cmd/wof-spatial-intersects/main.go
	go build -tags=$(TAGS) -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spatial-pip cmd/wof-spatial-pip/main.go
	go build -tags=$(TAGS) -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-spatial-update-hierarchies cmd/wof-spatial-update-hierarchies/main.go

cli-validate:
	go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -o bin/wof-validate cmd/wof-validate/main.go	

# SPECS

spec-placetypes:
	# fetch wof-placetypes repo here...
	go run cmd/wof-placetypes-compile-spec/main.go > placetypes.json.tmp
	mv placetypes.json.tmp placetypes/placetypes.json
	go run cmd/wof-placetypes-render-spec/main.go -path placetypes/docs/images/placetypes.png

# WASM

wasmjs-format:
	GOOS=js GOARCH=wasm \
		go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags wasmjs \
		-o format/www/wasm/wof_format.wasm \
		cmd/wof-format-wasm/main.go

wasmjs-placetypes:
	GOOS=js GOARCH=wasm \
		go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags wasmjs \
		-o www/wasm/wof_placetypes.wasm \
		cmd/wof-placetypes-wasm/main.go

wasmjs-validate:
	GOOS=js GOARCH=wasm \
		go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags wasmjs \
		-o validate/www/wasm/wof_validate.wasm \
		cmd/wof-validate-wasm/main.go

# LAMBDA

lambda:
	@make lambda-findingaids-resolverd

lambda-findingaids-resolverd:
	if test -f bootstrap; then rm -f bootstrap; fi
	if test -f resolverd.zip; then rm -f resolverd.zip; fi
	GOARCH=arm64 GOOS=linux go build -mod $(GOMOD) -ldflags="$(LDFLAGS)" -tags lambda.norpc -o bootstrap cmd/wof-findingaid-resolverd/main.go
	zip resolverd.zip bootstrap
	rm -f bootstrap

# TESTS

test-fetch:
	@make cli-fetch
	./bin/wof-fetch-records -verbose 1360695651


# MISC

bump-version:
	perl -i -p -e 's/github.com\/whosonfirst\/go-whosonfirst\/$(OLD)/github.com\/whosonfirst\/go-whosonfirst\/$(NEW)/g' go.mod
	perl -i -p -e 's/github.com\/whosonfirst\/go-whosonfirst\/$(OLD)/github.com\/whosonfirst\/go-whosonfirst\/$(NEW)/g' README.md
	find . -name '*.go' | xargs perl -i -p -e 's/github.com\/whosonfirst\/go-whosonfirst\/$(OLD)/github.com\/whosonfirst\/go-whosonfirst\/$(NEW)/g'

bump-http:
	find . -name '*.go' | xargs perl -i -p -e 's/github.com\/aaronland\/go-http\/$(OLD)/github.com\/aaronland\/go-http\/$(NEW)/g'

bump-github:
	find . -name '*.go' | xargs perl -i -p -e 's/github.com\/google\/go-github\/$(OLD)/github.com\/google\/go-github\/$(NEW)/g'
