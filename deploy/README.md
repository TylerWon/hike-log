# deploy

## Architecture

### Application

The backend and frontend of the application run in a Kubernetes cluster on a Hetzner VPS. Access the Hetzner console to manage the VPS configuration. To connect to the VPS or Kubernetes cluster directly, see below.

K3s was used to bootstrap the Kubernetes cluster on the VPS. It comes with some add-ons installed (ex. containerd/cri-dockerd container runtime, Flannel Container Network Interface, etc.). The only other add-on installed was cert-manager to generate TLS certificates. All manifests for the application are located in [deploy/k8s](deploy/k8s).

### Container Image Registry

Container images for the backend and frontend apps are stored in the GitHub Container Registry (GHCR). They are available in the [hike-log-frontend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-frontend) and [hike-log-backend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-backend) GitHub packages. New images are pushed to these packages by the [push-frontend-image.yaml](.github/workflows/push-frontend-image.yaml) and [push-backend-image.yaml](.github/workflows/push-backend-image.yaml) GitHub workflows.

### Database

NeonDB is used for the database. Access the Neon console to manage the database configuration.

### Object Storage

Cloudflare R2 is used for object storage. The bucket is publicly accessible at [r2.hikelog.tylerwon.com](https://r2.hikelog.tylerwon.com). Access the Cloudflare console to manage the R2 bucket configuration.

### DNS

The frontend is available at [hikelog.tylerwon.com](https://hikelog.tylerwon.com) while the backend runs at [api.hikelog.tylerwon.com](https://api.hikelog.tylerwon.com]). Both these domains point to the VPS running the application Kubernetes cluster. The DNS provider for tylerwon.com is Cloudflare. Access the Cloudflare console to manage the DNS configuration.

## Connecting to the VPS from your machine

1. Open a terminal
2. Connect via SSH by running `ssh root@5.78.210.178`
   - Note: The server was configured with an SSH key when it was provisioned. You must have this SSH key on your machine in order to connect.
3. Verify the terminal prints `Welcome to Ubuntu 26.04.1 LTS (GNU/Linux 7.0.0-44-generic x86_64)`

## Connecting to the Kubernetes Cluster from your machine

1. Connect to the VPS
2. Copy the kubeconfig from `/etc/rancher/k3s/k3s.yaml` to your machine. For example: `scp root@5.78.210.178:/etc/rancher/k3s/k3s.yaml /User/Downloads`.
3. Replace the IP in the `server` field with the IP of the VPS (5.78.210.178)
4. If you already have a kubeconfig on your machine, either merge the new config into it or keep them separate. Otherwise, simply move the new config to `~/.kube/config`.
5. Try a kubectl command to test the connection: `kubectl get namespace`
