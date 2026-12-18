#!/bin/bash
# Recreates the Roux Photo Wall ECS Express Mode service. I will be deleting the service to avoid cost after it is either looked at or completed till it is needed to be presented as an MVP for the photography group
# Usage: bash deploy/create-service.sh
set -euo pipefail
export MSYS_NO_PATHCONV=1

ACCOUNT=078852545386
REGION=us-east-2

# Always use the newest registered task definition (e.g. roux-photo-wall:3)
TASK_DEF=$(aws ecs describe-task-definition --task-definition roux-photo-wall \
  --query "taskDefinition.taskDefinitionArn" --output text)
echo "Using task definition: $TASK_DEF"

aws ecs create-express-gateway-service \
  --infrastructure-role-arn arn:aws:iam::$ACCOUNT:role/roux-wall-ecs-infra \
  --task-definition-arn "$TASK_DEF" \
  --service-name roux-photo-wall \
  --health-check-path /healthz \
  --scaling-target '{"minTaskCount":1,"maxTaskCount":2}' \
  --monitor-resources