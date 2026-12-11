#!/bin/bash
set -euxo pipefail

# 1 GB swap so the Go build fits on a micro instance
fallocate -l 1G /swapfile && chmod 600 /swapfile && mkswap /swapfile && swapon /swapfile

dnf install -y docker git
systemctl enable --now docker

git clone https://github.com/Wappromain/roux-photo-wall.git /opt/wall
cd /opt/wall
docker build -t roux-photo-wall .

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