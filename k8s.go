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
	secretName	string
	namespace 	string
	data				map[string]string
)

func detectNamespace() (string, error) {
	if ns := os.Getenv("POD_NAMESPACE"); ns != "" {
		return ns, nil
	}
	data, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
	if err != nil {
		return "", fmt.Errorf("read pod namespace: %w", err)
	}
	return string(data), nil
}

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

func CreateSecret(k8sSecret any) error {
	s := k8sSecret.(K8sSecret)

	k8s, err := K8sConnect()
	Logger(err, "Failed API server connect", "FATAL")

	if s.Namespace != "" {
		namespace = s.Namespace
	} else {
		namespace, err = detectNamespace()
		Logger(err, "Failed to detect namespace", "FATAL")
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
		for _, kv := range s.Kv {
			k, v, found := strings.Cut(kv, "=")
			
			if found {
				data[k] = v
			} else {
				Logger(nil, "keyvalue parsing error on "+s.DN, "WARN")
			}
		}
	}

	secret := &corev1.Secret{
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	created, err := k8s.CoreV1().Secrets(namespace).Create(ctx, secret, metav1.CreateOptions{})
	if apierrors.IsAlreadyExists(err) {
		existing, getErr := k8s.CoreV1().Secrets(namespace).Get(ctx, secretName, metav1.GetOptions{})
		if getErr != nil {
			return fmt.Errorf("get existing secret: %w", getErr)
		}
		existing.Type = secret.Type
		existing.Data = secret.Data
		existing.StringData = secret.StringData
		existing.Labels = secret.Labels
		existing.Annotations = secret.Annotations

		updated, updErr := k8s.CoreV1().Secrets(namespace).Update(ctx, existing, metav1.UpdateOptions{})
		if updErr != nil {
			return fmt.Errorf("update secret: %w", updErr)
		}
		created = updated
	} else if err != nil {
		return fmt.Errorf("create secret: %w", err)
	}

	Logger(nil, fmt.Sprintf("Created secret %s/%s\n", created.Namespace, created.Name), "DEBUG")
	return nil
}
