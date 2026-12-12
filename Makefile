.PHONY: verify zero-click payload dev-help

verify:
	bash scripts/zero_click_verify.sh

zero-click: verify
	bash scripts/zero_click_dev.sh

payload:
	bash scripts/zero_click_payload.sh

dev-help:
	@echo "Verify:     make verify"
	@echo "Dev state:  make zero-click"
	@echo "Payload:    make payload   # real zero-click product payload"
	@echo "E2E guide:  END_TO_END.md"
