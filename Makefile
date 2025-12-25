build-windows:
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/GoogleMapsFetcher.exe

build-windows-small: build-windows
	upx --best bin/GoogleMapsFetcher.exe
