#!/bin/bash
set -euxo pipefail
cd /opt/wall

# build the new image first, so the old container keeps serving during the build
docker build -t roux-photo-wall .

docker rm -f wall || true
docker run -d --restart unless-stopped --name wall -p 80:8080 \
  -e STORE=dynamo \
  -e AWS_REGION=us-east-2 \
  -e DYNAMO_TABLE=roux-photos \
  -e IMAGE_BASE_URL=https://roux-photo-wall-wappromain.s3.us-east-2.amazonaws.com \
  --log-driver=awslogs \
  --log-opt awslogs-region=us-east-2 \
  --log-opt awslogs-group=/roux-photo-wall \
  --log-opt awslogs-stream=wall \
  roux-photo-wall