package main

import (
	"regexp"
	"strings"
)

func Summon() {

	// init local maps
	Files = make(map[string]File)						// DN:file
	Secrets = make(map[string]K8sSecret)		// DN:secret

	// define regex
	hasKeepalivedOC := regexp.MustCompile("keepalived")

	// LDAP connect
	l, err := LDAPConnect()
	Logger(err, "Connection error", "FATAL")

	defer l.Close()

	// bind and search for files that need updating
	result, err := LDAPSearch(l, C.HostDN, []string{"modifyTimestamp", "structuralObjectClass"})
	Logger(err, "LDAP search error", "WARN")
	
	// mark files that need updating
	for _, entry := range result.Entries {
		// convert mtime
		ldapMtime, err := ConvertLDAPtoRFC3339(entry.GetAttributeValue("modifyTimestamp"))
		if err != nil {
			Logger(err, "Failed converting LDAP time to RFC3339", "WARN")
			continue
		}   

		/* MAYBE MOVE TO WRITER
		// check for file and get mtime
		exists, fileOnDiskMtime := FileExist(f.Path)
		if ! exists {
			Files[f.DN] = f
			continue
		}
		*/

		// compare LDAP and stored mtime
		if ldapMtime.After(Timetable[entry.DN]) {
			Logger(nil, "Queueing outdated file: "+entry.DN, "DEBUG")
			Timetable[entry.DN] = ldapMtime

			// add to k8s or files queue
			if entry.GetAttributeValue("structuralObjectClass") == "k8sSecretGeneric" {
				s := K8sSecret{
						DN: entry.DN,
				}

				Secrets[entry.DN] = s
				Logger(nil, "Added to k8s queue: "+entry.DN, "DEBUG")
			} else {
				f := File{
					DN: entry.DN,
				}

				Files[entry.DN] = f
				Logger(nil, "Added to files queue: "+entry.DN, "DEBUG")
			}
		}
	}

	if C.Kubernetes == true {
		// Create k8s secrets
		for _, secret := range Secrets {

			// Request remaining attributes from LDAP and add to struct
			result, err = LDAPSearch(l, secret.DN, []string{"*"})
			if err != nil {
				Logger(err, "LDAP search error", "WARN")
				continue
			}

			err = result.Entries[0].Unmarshal(&secret)
			Logger(err, "Unmarshal error", "FATAL")
	
			err = CreateSecret(secret)
			Logger(err, "Failed to create "+secret.DN, "FATAL")
		}
	} else {
		// Grab file data from LDAP for files needing update
		for _, file := range Files {

			// Request remaining attributes from LDAP and add to struct
			result, err = LDAPSearch(l, file.DN, []string{"*"})
			if err != nil {
				Logger(err, "LDAP search error", "WARN")
				continue
			}

			err = result.Entries[0].Unmarshal(&file)
			if err != nil {
				Logger(err, "Unmarshal error", "FATAL")
			}

			// Convert objectClass slice to byte slice
			objectClassesString:= strings.Join(file.ObjectClass, "")
			objectClasses := []byte(objectClassesString)
				
			// Format data based on objectClass
			switch {
				case hasKeepalivedOC.Match(objectClasses):
					f := Kalived{}
					err = result.Entries[0].Unmarshal(&f)
					Logger(err, "Unmarshal error", "FATAL")

					Logger(nil, "Writing keepalived instance ("+f.InstanceName+"): "+f.Path, "DEBUG")

					err = FormatKeepalived(f, "kinstance")
					Logger(err, "Formatting error", "WARN")

					break
		
				default:
					f := Files[file.DN]
					err = result.Entries[0].Unmarshal(&f)
					Logger(err, "Unmarshal error", "FATAL")

					Logger(nil, "Writing generic config file to "+f.Path, "DEBUG")

					mtime, err := ConvertLDAPtoRFC3339(f.Mtime)
					if err != nil {
						Logger(err, "Failed converting LDAP time to RFC3339", "WARN")
						continue
					}

					err = WriteFile(f.Path, f.Data, f.Perm, mtime)
					Logger(err, "File generation error", "FATAL")
			}
		}

		PublishFiles()
	}
}
