# Deploy to Kubernetes

Goal: run Book tracker on your cluster: one pod, a persistent volume for the database and covers, sign-in through
pocket-id, HTTPS through your ingress.

> The image has been built and run locally, and the manifest parses, but **it has never been applied to a real cluster**.
> Expect to adjust names (storage class, ingress class, registry) to your setup.

> **On the author's homelab** (Argo CD, Cloudflare Tunnel, `books.zgurl.fr`) the manifests live in the
> `homelab-apps` repository, directory `book-tracker/`, and follow that repository's conventions. Build the image for
> both architectures and push it: `docker buildx build --platform linux/amd64,linux/arm64 --build-arg COMMIT=$(git rev-parse HEAD) -t ghcr.io/arnaduga/book-tracker:$(cat VERSION) --push .`
> The rest of this page describes the generic, standalone manifest.

## Image built by GitHub Actions

`.github/workflows/docker.yml` runs `make test` and builds the multi-architecture image (amd64 and arm64) on every push
to `main`, and pushes it to `ghcr.io/<owner>/book-tracker` with the tags `sha-<commit>`, `main` and the content of
`VERSION`. Pull requests only run the tests and a build. The digest of each pushed image is in the job summary: pin
that digest in your deployment rather than a moving tag.

The first time, the package is private: on GitHub, open the package *book-tracker* > *Package settings* > *Change
visibility* and make it public (or give your cluster an image pull secret).

## Prerequisites

- A cluster with a `longhorn` storage class (or change `storageClassName` in the manifest).
- An ingress controller and a DNS name for the application, served over HTTPS.
- A container registry the cluster can pull from.
- A pocket-id OIDC client ([Connect pocket-id](connect-pocket-id.md)), with the final callback URL
  `https://<app-url>/auth/callback` added.
- `docker` and `kubectl` on your machine, with `kubectl` pointing at the right cluster (check with
  `kubectl config current-context`).

## Steps

1. **Build and push the image.**

   ```sh
   docker build -t <registry>/book-tracker:$(cat VERSION) .
   docker push <registry>/book-tracker:$(cat VERSION)
   ```

2. **Fill in the manifest** `deploy/k8s/book-tracker.yaml`:

   | Placeholder | Value |
   | --- | --- |
   | `CHANGE_ME_REGISTRY` and `CHANGE_ME_VERSION` (image) | the registry and the version you pushed; pin the digest (`:0.1.0@sha256:...`) if you can, never `latest` |
   | `BT_PUBLIC_URL` | the final HTTPS address, for example `https://books.example.org` |
   | `BT_OIDC_CLIENT_ID` | the pocket-id client id |

   The manifest also ships a `NetworkPolicy`: the pod may only resolve DNS and reach HTTPS addresses outside your LAN.
   If pocket-id lives on a private address, uncomment the extra egress rule for it, otherwise sign-in fails. Narrow the
   ingress rule to your ingress controller's namespace.

   `BT_OIDC_ISSUER` and `BT_ADMIN_GROUP` are already set for this installation; change them if yours differ.

3. **Create the namespace and the Secret** (the secrets never go in the manifest):

   ```sh
   kubectl create namespace book-tracker
   kubectl -n book-tracker create secret generic book-tracker \
     --from-literal=BT_OIDC_CLIENT_SECRET='<client secret>' \
     --from-literal=GOOGLE_BOOKS_API_KEY='<books api key>'
   ```

   The Google key is optional: leave it out to skip that source.

4. **Apply the manifest.**

   ```sh
   kubectl apply -f deploy/k8s/book-tracker.yaml
   kubectl -n book-tracker rollout status deployment/book-tracker
   ```

5. **Expose the service** with an Ingress for your controller. This is an example; the manifest does not include one:

   ```yaml
   apiVersion: networking.k8s.io/v1
   kind: Ingress
   metadata:
     name: book-tracker
     namespace: book-tracker
   spec:
     ingressClassName: <your-ingress-class>
     tls:
       - hosts: [books.example.org]
         secretName: <your-tls-secret>
     rules:
       - host: books.example.org
         http:
           paths:
             - path: /
               pathType: Prefix
               backend:
                 service:
                   name: book-tracker
                   port:
                     name: http
   ```

## Check that it works

```sh
kubectl -n book-tracker logs deployment/book-tracker
```

The log shows `OIDC sign-in enabled (...)` and `listening on :8080`. Then open `https://<app-url>`: the sign-in page
offers **Sign in with pocket-id**. After signing in, an administrator sees **Administration**.

## Updating

Push a new image tag, change the `image:` line (or use `kubectl rollout restart`), and apply. The strategy is
`Recreate`: the old pod stops before the new one starts, so there is a few seconds of downtime but never two writers on
the database.

## Things to keep in mind

- Keep **one replica**: SQLite has a single writer. Do not scale the deployment up.
- Do **not** set `BT_DEV_LOGIN` or `BT_TLS_CERT` in the cluster.
- Back up the volume: [Back up and restore](back-up-and-restore.md).

See also: [Configuration reference](../reference/configuration.md), [Architecture](../explanation/architecture.md).
