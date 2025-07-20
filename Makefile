build_app:
	@go build
	@cp niceify "${HOME}/.local/bin/"
