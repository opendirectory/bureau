# Prerequisites

Before testing bureau with your own LDAP directory, you must add the custom schemas for the config files. At minimum, you will need to `configFile` objectClass. The other schemas provide support for specific use cases.

1. Clone the repository:

```
git clone https://github.com/slapcat/bureau.git
```

2. Add the `configFile` schema:

```
ldapadd -Y EXTERNAL -H ldapi:/// -f bureau/schemas/configFile.ldif
```

3. For Keepalived and Kubernetes support, add the additional schemas:

```
ldapadd -Y EXTERNAL -H ldapi:/// -f bureau/schemas/keepalivedGlobalConfig.ldif
ldapadd -Y EXTERNAL -H ldapi:/// -f bureau/schemas/keepalivedVRRPGroupConfig.ldif
ldapadd -Y EXTERNAL -H ldapi:/// -f bureau/schemas/keepalivedVRRPInstanceConfig.ldif
ldapadd -Y EXTERNAL -H ldapi:/// -f bureau/schemas/k8sSecretGeneric.ldif
```
