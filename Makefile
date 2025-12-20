.PHONY: align-tables build-align-tables

# Build the align-tables tool
build-align-tables:
	cd tools/align-tables && go build -o align-tables .

# Align markdown tables in docs folder
align-tables: build-align-tables
	./tools/align-tables/align-tables docs
