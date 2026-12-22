terraform {
  required_providers {
    ngrok = {
      source  = "ngrok/ngrok"
      version = "~> 0.8.0"
    }
  }
}

# Set the NGROK_API_KEY environment variable to an access token (recommended)
provider "ngrok" {}

# Or configure explicitly
# provider "ngrok" {
#   api_key = "ngrok_pat_YOUR_TOKEN"
# }
