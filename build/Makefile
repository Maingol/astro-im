.PHONY: doc

BUILD_TIME := $(shell date +"%Y-%m-%d %H:%M:%S")
GIT_COMMIT := $(shell git show -s --pretty=format:%h)
GO_VERSION := $(shell go version)
ROOT_NAME := astroim
BUILD_PATH := ./bin/${ROOT_NAME}
BUILD_CMD_USER_PATH = './build/bin/cmd-user'
Bin_File := ${ROOT_NAME}-linux-amd64

AWS_TEST_IP := 54.89.254.247
HETZNER_TEST_IP := 5.78.28.90
AWS_PROD_IP := 18.170.56.255

linux:
	@echo "start build for linux..."
	GOOS=linux GOARCH=amd64 go build -v -ldflags "-w -s -X '${ROOT_NAME}/version.BuildNumber=${GIT_COMMIT}' -X '${ROOT_NAME}/version.BuildTime=${BUILD_TIME}' -X '${ROOT_NAME}/version.GoVersion=${GO_VERSION}'" -o $(BUILD_PATH)-linux-amd64  ./cmd
	chmod +x $(BUILD_PATH)-linux-amd64

linux-arm:
	@echo "start build for linux..."
	GOOS=linux GOARCH=arm64 go build -v -ldflags "-w -s -X '${ROOT_NAME}/version.BuildNumber=${GIT_COMMIT}' -X '${ROOT_NAME}/version.BuildTime=${BUILD_TIME}' -X '${ROOT_NAME}/version.GoVersion=${GO_VERSION}'" -o $(BUILD_PATH)-linux-amd64  ./cmd
	chmod +x $(BUILD_PATH)-linux-amd64

macos:
	@echo "start build for macos..."
	GOOS=darwin GOARCH=amd64 go build -v -ldflags "-w -s -X '${ROOT_NAME}/version.BuildNumber=${GIT_COMMIT}' -X '${ROOT_NAME}/version.BuildTime=${BUILD_TIME}' -X '${ROOT_NAME}/version.GoVersion=${GO_VERSION}'" -o $(BUILD_PATH)-darwin-amd64  ./cmd
	chmod +x $(BUILD_PATH)-darwin-amd64

win:
	@echo "start build for windows..."
	GOOS=windows GOARCH=amd64 go build -v -ldflags "-w -s -X '${ROOT_NAME}/version.BuildNumber=${GIT_COMMIT}' -X '${ROOT_NAME}/version.BuildTime=${BUILD_TIME}' -X '${ROOT_NAME}/version.GoVersion=${GO_VERSION}'" -o $(BUILD_PATH)-windows-amd64.exe  ./cmd

all: macos linux win

stop:
	killall app

doc:fmt
	swag init -g cmd/main.go
	swag fmt -g cmd/main.go
fmt:
	gofmt -l -w ../user-center

restart:stop run

run:
	gofmt -l -w ../user-center
	git pull
	swag init -g app/main.go
	nohup go run  app/*.go &

#make deploy-api-aws-test -f ./build/Makefile
deploy-api-aws-test: linux doc
	ssh ubuntu@$(AWS_TEST_IP) rm -rf /home/ubuntu/api-service/astroim/bin/$(Bin_File)
	rsync -avP ./bin/$(Bin_File) ubuntu@$(AWS_TEST_IP):/home/ubuntu/api-service/astroim/bin
	rsync -avP ./scripts/* ./docs ./config/setup/aws-test/*  ubuntu@$(AWS_TEST_IP):/home/ubuntu/api-service/astroim
	ssh ubuntu@$(AWS_TEST_IP) 'cd /home/ubuntu/api-service/astroim ; sh restart.sh'

#make deploy-hetzner-test -f ./build/Makefile
deploy-hetzner-test: linux doc
	ssh root@$(HETZNER_TEST_IP) rm -rf /root/api-service/astroim/bin/$(Bin_File)
	rsync -avP ./bin/$(Bin_File) root@$(HETZNER_TEST_IP):/root/api-service/astroim/bin
	rsync -avP ./scripts/* ./docs ./config/setup/hetzner-test/*  root@$(HETZNER_TEST_IP):/root/api-service/astroim
	ssh root@$(HETZNER_TEST_IP) 'cd /root/api-service/astroim ; sh restart.sh'

#make deploy-api-aws-prod -f ./build/Makefile
deploy-api-aws-prod: linux doc
	ssh ubuntu@$(AWS_PROD_IP) rm -rf /home/ubuntu/api-service/astroim/bin/$(Bin_File)
	rsync -avP ./bin/$(Bin_File) ubuntu@$(AWS_PROD_IP):/home/ubuntu/api-service/astroim/bin
	rsync -avP ./scripts/* ./docs ./config/setup/aws-prod/*  ubuntu@$(AWS_PROD_IP):/home/ubuntu/api-service/astroim
	ssh ubuntu@$(AWS_PROD_IP) 'cd /home/ubuntu/api-service/astroim ; sh restart.sh'

