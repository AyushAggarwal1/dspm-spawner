default:
	@./scripts/build/build.sh
install:
	@echo "Installing.."
	@sudo cp bin/dbscanner /usr/local/bin/