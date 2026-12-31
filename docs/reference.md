# Configuration

## Example

```yaml
debug: true
daemon: true
kubernetes: false

update_interval: 600
restart_service_on_change: true

server: ldap://ldap.example.com
binddn: cn=bureau,ou=services,dc=example,dc=com
password: SomeSecretPassword
base: ou=config,dc=example,dc=com
host_specific_entries: true
override_hostname:
```

## Config Reference

| Parameter | Default | Description |
| --- | --- | --- |
| `debug` | `true` | Enables or disables debug logging output. |
| `daemon` | `true` | Runs the process as a daemon. |
| `update_interval` | `600` | Time interval (in seconds) between configuration update checks. |
| `restart_service_on_change` | `true` | Automatically restarts the associated service when configuration changes are detected. `serviceName` must be set on the LDAP entry. Only supported with systemd at the moment. |
| `server` | `ldap://opendirectory.net` | URI of the LDAP server to connect to. |
| `binddn` | `cn=example,ou=admins,dc=opendirectory,dc=net` | Distinguished Name (DN) used to bind/authenticate to the LDAP server. |
| `password` | `Passw0rd` | Password for authenticating the `binddn` account. |
| `base` | `ou=config,dc=example,dc=opendirectory,dc=net` | Base DN used as the starting point for LDAP searches. Search operations filter by the [objectClasses](#Built-in Schemas). |
| `host_specific_entries` | `true` | Enables looking up configuration entries specific to the current host (expected base will be `cn=<hostname>,<base>`). |
| `override_hostname` | null | Optional value to override the system's hostname when querying host-specific entries. Useful for forcing multiple machines to sync the same files. |

## Config Location

The bureau configuration is looked for in these locations in order of precedence:

- same directory as the binary
- ~/.bureau.yaml
- ~/.config/bureau/bureau.yaml
- /etc/bureau/bureau.yaml

# k8sSecretGeneric Attributes

| Attribute Type | K8s Property | Description |
| --- | --- | --- |
| CN | secret name and key of the `data` value if it is specified | The secret name defaults to the CN, but it can be overriden by adding the `secretName` attribute to the entry. |
| secretName | secret name | Optional. Used in place of CN if specified. |
| data | multi-line secret data | Will override any `kv` attributes if set. |
| kv | secret data | Key-value pair expressed as `key=value`. Multiple `kv` attributes can be set. These cannot be used if `data` is set. |
| namespace | namespace of the secret object | Defaults to wherever the bureau deployment is running. This is the `bureau` namespace when using the [premade manifest](k8s-quickstart.md). |

## Example

**LDAP Entry**

```
dn: cn=hello.txt,cn=k8s,ou=config,dc=nabasny,dc=com
objectClass: k8sSecretGeneric
objectClass: top
cn: hello.txt
data: Hello World!
namespace: default
secretName: hello
```

**K8s Secret**

```
apiVersion: v1
data:
  hello.txt: SGVsbG8gV29ybGQh
kind: Secret
metadata:
  labels:
    managed-by: bureau
  name: hello
  namespace: default
type: Opaque
```

# Built-in Schemas

## Generic

- [configFile](../schemas/configFile.ldif)

## Keepalived

- [keepalivedGlobalConfig](../schemas/keepalivedGlobalConfig.ldif)
- [keepalivedVRRPGroupConfig](../schemas/keepalivedVRRPGroupConfig.ldif)
- [keepalivedVRRPInstanceConfig](../schemas/keepalivedVRRPInstanceConfig.ldif)

## Kubernetes

- [k8sSecretGeneric](../schemas/k8sSecretGeneric.ldif)
