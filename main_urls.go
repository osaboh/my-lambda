package main

import (
	"context"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

//func handler(ctx context.Context) (string, error) {
//	return "Hello from AL2023!", nil
//}

func handler(ctx context.Context, request events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	return events.LambdaFunctionURLResponse{
		StatusCode: 200,
		Body:       "Hello from Function URL!",
	}, nil
}

func main() {
	lambda.Start(handler)
}
