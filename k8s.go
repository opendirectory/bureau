package main

import (
	"fmt"
	"os"
	"time"
	"strings"
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var (
	namespace		string
	secretName	string
	data				map[string]string
	Manifests		map[string]*corev1.Secret
)

func K8sConnect() (*kubernetes.Clientset, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("in-cluster config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create clientset: %w", err)
	}

	return clientset, nil
}

func BuildSecret(k8sSecret any) error {

	s := k8sSecret.(K8sSecret)

	if s.Namespace != "" {
		namespace = s.Namespace
	} else {
		if ns := os.Getenv("POD_NAMESPACE"); ns != "" {
			namespace = ns
		} else {
			nsfile, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
			Logger(err, "No namespace found", "WARN")

			namespace = string(nsfile)
		}
	}

	if s.SecretName != "" {
		secretName = s.SecretName
	} else {
		secretName = s.CN
	}

	data = make(map[string]string)

	if s.Data != "" {
		data[s.CN] = s.Data
	} else {
		if len(s.Kv) == 0 {
			return nil
		}
		for _, kv := range s.Kv {
			k, v, found := strings.Cut(kv, "=")
			
			if found {
				data[k] = v
			} else {
				Logger(nil, "keyvalue parsing error on "+s.DN, "WARN")
			}
		}
	}

	Logger(nil, fmt.Sprintf("Building secret %s/%s\n", namespace, secretName), "DEBUG")
	if existing, ok := Manifests[namespace+"_"+secretName]; ok {
		for k, v := range data {
			existing.StringData[k] = v
		}
	} else {
		Manifests[namespace+"_"+secretName] = &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      secretName,
				Namespace: namespace,
				Labels: map[string]string{
					"managed-by": "bureau",
				},
			},
			Type: corev1.SecretTypeOpaque,
			StringData: data,
		}
	}

	return nil
}

func CreateSecrets() {
	k8s, err := K8sConnect()

	Logger(err, "Failed API server connect", "FATAL")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for key, secret := range Manifests {
		namespace, name, _ := strings.Cut(key, "_")
		Logger(nil, fmt.Sprintf("Creating secret %s/%s\n", namespace, name), "DEBUG")

		created, err := k8s.CoreV1().Secrets(namespace).Create(ctx, secret, metav1.CreateOptions{})
		if apierrors.IsAlreadyExists(err) {
			existing, getErr := k8s.CoreV1().Secrets(namespace).Get(ctx, secretName, metav1.GetOptions{})
			Logger(getErr, "get existing secret", "WARN")

			existing.Type = secret.Type
			existing.Data = secret.Data
			existing.StringData = secret.StringData
			existing.Labels = secret.Labels
			existing.Annotations = secret.Annotations

			updated, updErr := k8s.CoreV1().Secrets(namespace).Update(ctx, existing, metav1.UpdateOptions{})
			Logger(updErr, "update secret", "WARN")

			created = updated
		} else if err != nil {
			Logger(err, "create secret", "WARN")
		}

		Logger(nil, fmt.Sprintf("Created secret %s/%s\n", created.Namespace, created.Name), "INFO")
		
		delete(Manifests, key)
	}
}
