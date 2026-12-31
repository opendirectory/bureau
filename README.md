# :card_index: Bureau

Bureau is a lightweight agent designed to synchronize configuration files from an LDAP server. It supports custom schemas for specific services and includes a default catchall schema.

# Features

- **RFC-Compliant:** Works with standard LDAP servers (OpenLDAP, Active Directory, 389, etc.).
- **Customizable:**  Uses globally valid OIDs and modifiable templates for application-specific configurations.
- **Versatile:** Practical for both servers and desktop users.
- **Cloud-Native:** Optionally runs in Kubernetes for syncing secrets from LDAP.
- **Fast & Efficient:** Lightweight design with in-memory tracking of LDAP changes.

# Getting Started

Bureau can be tested without any LDAP server setup by using our hosted [OpenDirectory](https://opendirectory.net) service. Check the [manual quickstart](docs/manual-quickstart.md#Managed-LDAP) if you are interested.

Before running it with your own directory, follow the [prerequisite](docs/prerequisites.md) setup.

Now you're ready to try bureau [locally](docs/manual-quickstart.md) or in [Kubernetes](docs/k8s-quickstart.md).

Check out our [reference](docs/reference.md) page if you have questions about configuring bureau or its LDAP entries.
