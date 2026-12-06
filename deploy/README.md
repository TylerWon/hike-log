# deploy

## Architecture

### Application

The backend and frontend of the application run in a Kubernetes cluster on a single Hetzner VPS. K3s is used for the Kubernetes distribution.

### Container Image Registry

Container images for the backend and frontend apps are stored in the GitHub Container Registry (GHCR). They are available in the [hike-log-frontend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-frontend) and [hike-log-backend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-backend) GitHub packages, respectively.

### Database

NeonDB is used for the database.

### Object Storage

Cloudflare R2 is used for object storage. The bucket is publicly accessible at [r2.hikelog.tylerwon.com](https://r2.hikelog.tylerwon.com).

### DNS

The frontend is available at [hikelog.tylerwon.com](https://hikelog.tylerwon.com) while the backend runs at [api.hikelog.tylerwon.com](https://api.hikelog.tylerwon.com]). The domain registrar for tylerwon.com is GoDaddy but its DNS provider was switched to Cloudflare since the R2 bucket needs its domain managed by Cloudflare in order to be publicly accessible.
