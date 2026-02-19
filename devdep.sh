export NAMESPACE=test-1

kubectl create namespace $NAMESPACE

cat <<EOF | kubectl apply -f -
apiVersion: v1
kind: ServiceAccount
metadata:
  name: spiffe-mtls-validator
  namespace: $NAMESPACE
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: spiffe-mtls-validator
  namespace: $NAMESPACE
  labels:
    app: spiffe-mtls-validator
spec:
  selector:
    matchLabels:
      app: spiffe-mtls-validator
  template:
    metadata:
      labels:
        app: spiffe-mtls-validator
        spiffe.io/spire-managed-identity: "true"
    spec:
      serviceAccountName: spiffe-mtls-validator
      containers:
        - name: app
          image: golang:1.24.5-bookworm
          command: ["/bin/bash","-c","sleep inf"]
          securityContext:
            runAsUser: 0
            runAsGroup: 0
          volumeMounts:
            - name: spiffe-workload-api
              mountPath: /run/secrets/workload-spiffe-uds
              readOnly: true
          env:
            - name: SPIFFE_ENDPOINT_SOCKET
              value: /run/secrets/workload-spiffe-uds
      volumes:
        - name: spiffe-workload-api
          csi:
            driver: "csi.spiffe.io"
            readOnly: true
---
apiVersion: v1
kind: Service
metadata:
  name: spiffe-mtls-validator
  labels:
    app: spiffe-mtls-validator
    namespace: $NAMESPACE
spec:
  ports:
    - port: 8443
      name: http
  selector:
    app: spiffe-mtls-validator
---
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: spiffe-mtls-validator-server
spec:
  className: spire-server-spire
  fallback: true
  federatesWith:
    - cluster-b
  hint: default
  podSelector:
    matchLabels:
      app: "spiffe-mtls-validator"
  spiffeIDTemplate: spiffe://{{ .TrustDomain }}/ns/{{ .PodMeta.Namespace }}/sa/{{
    .PodSpec.ServiceAccountName }}
EOF