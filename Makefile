BINARY_NAME=adjustcpurequest
.PHONY: all buildl buildw run gotool clean help
buildw:
	env CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ${BINARY_NAME} . && upx -9 ${BINARY_NAME}
buildl:
	env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ${BINARY_NAME} . && upx -9 ${BINARY_NAME}
all: gotool buildl buildw
run:
	@go run ./

gotool:
	go fmt  ./...
	go vet  ./...

clean:
	@if [ -f ${BINARY} ] ; then rm ${BINARY} ; fi

help:
	@echo "make - 格式化 Go 代码, 并编译生成二进制文件"
	@echo "make build - 编译 Go 代码, 生成二进制文件"
	@echo "make run - 直接运行 Go 代码"
	@echo "make clean - 移除二进制文件和 vim swap files"
	@echo "make gotool - 运行 Go 工具 'fmt' and 'vet'"	
