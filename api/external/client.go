package external

import (
	"context"
	"log"
	"path/filepath"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	ClientSet  *kubernetes.Clientset
	Namespaces []string
}

func New(path string) (*Client, error) {
	kubeconfig := filepath.Join(
		path, "config",
	)

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)

	if err != nil {
		log.Fatal(err)
	}

	clientset, err := kubernetes.NewForConfig(config)

	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	namespaces, err := clientset.CoreV1().Namespaces().List(context.TODO(), v1.ListOptions{})

	if err != nil {
		log.Fatal("Unable to get list of Namespaces")
		log.Fatal(err)
	}

	namespacesNames := make([]string, len(namespaces.Items))
	for i := range namespaces.Items {
		namespacesNames[i] = namespaces.Items[i].Name
	}

	return &Client{ClientSet: clientset, Namespaces: namespacesNames}, nil
}

func (c *Client) ListNamespaces() {
	for _, name := range c.Namespaces {
		log.Println(name)
	}
}
