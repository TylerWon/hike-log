# deploy

## Architecture

### Application

The backend and frontend of the application run in a Kubernetes cluster on a Hetzner VPS. Access the Hetzner console to manage the VPS configuration. To connect to the VPS or Kubernetes cluster directly, see below.

K3s was used to bootstrap the Kubernetes cluster on the VPS. It comes with some add-ons installed (ex. containerd/cri-dockerd container runtime, Flannel Container Network Interface, etc.). Additional add-ons were installed manually:

- `cert-manager` for generating TLS certificates to secure the Ingress
- `sealed-secrets` for creating encrypted Secret manifests which can be added to version control

All Kubernetes manifests for the application are located in [deploy/](.).

### Container image registry

Container images for the backend and frontend apps are stored in the GitHub Container Registry (GHCR). They are available in the [hike-log-frontend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-frontend) and [hike-log-backend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-backend) GitHub packages.

### Database

NeonDB is used for the database. Access the Neon console to manage the database configuration.

### Object storage

Cloudflare R2 is used for object storage. The bucket is publicly accessible at [r2.hikelog.tylerwon.com](https://r2.hikelog.tylerwon.com). Access the Cloudflare console to manage the R2 bucket configuration.

### DNS

The frontend is available at [hikelog.tylerwon.com](https://hikelog.tylerwon.com) while the backend runs at [api.hikelog.tylerwon.com](https://api.hikelog.tylerwon.com]). Both these domains point to the VPS running the application Kubernetes cluster. The DNS provider for tylerwon.com is Cloudflare. Access the Cloudflare console to manage the DNS configuration.

## Deployment process

### The `deploy` workflow

Deployments are automated with the [deploy](../.github/workflows/deploy.yaml) GitHub workflow. Simply push a change to the `production` branch to run the workflow. Changes to the branch require a PR.

The workflow authenticates with the cluster using the ServiceAccount defined in [ci-cd/](./ci-cd). If you are using the workflow to deploy to a cluster for the first time, these manifests should be applied manually first so the credentials can be added as a GitHub secret for the workflow.

### Rolling back

If a deploy went bad, revert the last PR on the `production` branch.

## Secrets management

Secrets are published to the repository as `SealedSecret`s which are encrypted secret manifests. A controller is configured in the cluster to unencrypt `SealedSecret`s into normal `Secret`s when they applied. This simplifies the deploy workflow as secrets do not need to be obtained from outside the repository (ex. from GitHub secrets) at runtime.

### Creating a SealedSecret manifest

Prerequisites:

- `kubeseal` installed
- Able to connect to the Kubernetes cluster. See "Connecting to the Kubernetes cluster from your machine" below for instructions.

1. Create a normal `Secret` manifest
2. Use `kubeseal` to create a `SealedSecret` from the `Secret`: `kubeseal -f my-secret.yaml -w my-sealed-secret.yaml`

## Connecting to the VPS from your machine

1. Open a terminal
2. Connect via SSH by running `ssh root@5.78.210.178`
   - Note: The server was configured with an SSH key when it was provisioned. You must have this SSH key on your machine in order to connect.
3. Verify the terminal prints `Welcome to Ubuntu 26.04.1 LTS (GNU/Linux 7.0.0-44-generic x86_64)`

## Connecting to the Kubernetes cluster from your machine

1. Connect to the VPS
2. Copy the kubeconfig from `/etc/rancher/k3s/k3s.yaml` to your machine. For example: `scp root@5.78.210.178:/etc/rancher/k3s/k3s.yaml /User/Downloads`.
   - Note: The kubeconfig resets on cluster restart
3. Replace the IP in the `server` field with the IP of the VPS (5.78.210.178)
4. If you already have a kubeconfig on your machine, either merge the new config into it or keep them separate. Otherwise, simply move the new config to `~/.kube/config`.
5. Try a kubectl command to test the connection: `kubectl get namespace`
