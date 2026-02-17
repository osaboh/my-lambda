#!/bin/bash -e

# aws configure set region ap-northeast-1

# build
GOOS=linux GOARCH=arm64 go build -o bootstrap main_urls.go

# deploy
AWS_REGION=ap-northeast-1 lambroll deploy --function-url=function_url.json


# test
AWS_REGION=ap-northeast-1 lambroll invoke --payload '{"key": "value"}'
