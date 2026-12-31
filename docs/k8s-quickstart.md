# Kubernetes Quickstart

The bureau container image can be used in Kubernetes to sync config/secret values into Kubernetes secrets. Both multi-line files and key-value pairs are supported.

## Prerequisites

Before following the below steps, ensure all prerequisites have been met, namely the [schema installation](prerequisites.md).

## Steps

1. Install the bureau deployment and required role bindings in the cluster:

```
kubectl apply -f https://raw.githubusercontent.com/opendirectory/bureau/refs/heads/main/k8s/bureau.yaml
```

2. Create the [bureau.yaml](reference.md#configuration) configuration file.

3. Add the bureau configuration to the cluster:

```
kubectl create secret generic bureau -n bureau --from-file=bureau.yaml
```

4. Restart bureau for the new configuration to take effect:

```
kubectl rollout restart -n bureau deploy bureau
```

5. Add a test entry to your directory. Be sure to update the DN to the correct path:

```
ldapadd -Y EXTERNAL -H ldapi:/// <<EOF
dn: cn=test,ou=config,dc=example,dc=com
cn: test
kv: key1=value1
kv: key2=value2
namespace: bureau
objectClass: k8sSecretGeneric
objectClass: top
EOF
```

Check the [Reference](reference.md#k8sSecretGeneric%20Attributes) page for an explanation of how the LDAP attributes are generated in the secret.

6. You should now see a Kubernetes secret in the cluster with the test data:

```
kubectl get secret -n bureau test -o yaml
```

```
apiVersion: v1
data:
  key1: dmFsdWUx
  key2: dmFsdWUy
kind: Secret
metadata:
  labels:
    managed-by: bureau
  name: test
  namespace: bureau
type: Opaque
```
