.PHONY: client-build server-build server-test fmt

client-build:
	@echo "client-build: use Unity (File → Build Settings) or the Unity batch-mode CLI"

server-build:
	$(MAKE) -C server build

server-test:
	$(MAKE) -C server test

fmt:
	$(MAKE) -C server fmt
