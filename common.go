package main

import (
	"log"
	"time"
	"text/template"
)

var (
	Tpl					*template.Template
	Files				map[string]File
	Secrets			map[string]K8sSecret
	Timetable		map[string]time.Time
)

type File struct {
	DN					string   `ldap:"dn"`
	Path				string   `ldap:"path"`
	Description	string   `ldap:"description"`
	CN					string   `ldap:"cn"`
	ObjectClass	[]string `ldap:"objectClass"`
	Data				string   `ldap:"data"`
	Perm				string   `ldap:"permissions"`
	Mtime				string	 `ldap:"modifyTimestamp"`
}

type K8sSecret struct {
	DN						string   `ldap:"dn"`
	CN						string   `ldap:"cn"`
	SecretName		string   `ldap:"secretName"`
	ObjectClass		[]string `ldap:"objectClass"`
	Data					string   `ldap:"data"`
	Kv						[]string `ldap:"kv"`
	Namespace			string	 `ldap:"namespace"`
}

func Logger(err error, msg any, level string) {
	switch level {
	case "FATAL":
		if err != nil {
			log.Fatalf("[%s] %s: %v", level, msg, err)
		}
	case "WARN":
		if err != nil {
			log.Printf("[%s] %s: %v", level, msg, err)
		}
	case "INFO":
		if err != nil {
			log.Printf("[%s] %s: %v", level, msg, err)
		}
	case "DEBUG":
		if !C.Debug {
			return
		}
		if err != nil {
			log.Printf("[%s] %s: %v", level, msg, err)
		} else {
			log.Printf("[%s] %v", level, msg)
		}
	}
}

func ConvertLDAPtoRFC3339(mtime string) (time.Time, error) {
	const ldapLayout = "20060102150405Z"
	t, err := time.Parse(ldapLayout, mtime)

	return t, err
}
