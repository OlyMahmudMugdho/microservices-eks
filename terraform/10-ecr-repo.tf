resource "aws_ecr_repository" "order_service_repo" {
  name                 = "order-service"
  image_tag_mutability = "IMMUTABLE"
  region               = "us-east-1"
}

resource "aws_ecr_repository" "user_service_repo" {
  name                 = "user-service"
  image_tag_mutability = "IMMUTABLE"
  region               = "us-east-1"
}
