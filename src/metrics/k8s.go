// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"os"
)

type PodMetadata struct {
	Namespace string
	PodName   string
	NodeName  string
}

func getMetadata() (*PodMetadata, error) {
	meta := &PodMetadata{}

	// Read namespace from service account file
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		nsBytes, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
		if err != nil {
			meta.Namespace = "unset-namespace"
			// Soft fail in the meantime that everyone migrates to using the NAMESPACE env var
			// return nil, fmt.Errorf("failed to read namespace after reading environment (not set): %w", err)
		}
		if len(nsBytes) > 0 {
			meta.Namespace = string(nsBytes)
		} else {
			meta.Namespace = "unset-namespace"
		}
	} else {
		meta.Namespace = namespace
	}

	// Get pod name from hostname
	podName := os.Getenv("POD_NAME")
	if podName == "" {
		podName, err := os.Hostname()
		if err != nil {
			meta.PodName = "unset-podname"
			// Soft fail in the meantime that everyone migrates to using the POD_NAME env var
			// return nil, fmt.Errorf("failed to get pod name after reading environment (not set): %w", err)
		}
		meta.PodName = podName
	} else {
		meta.PodName = podName
	}

	// Get Node Name from Environment Variable
	nodeName := os.Getenv("NODE_NAME")
	if nodeName == "" {
		meta.NodeName = "unset-nodename"
		// Soft fail in the meantime that everyone migrates to using the NODE_NAME env var
		// return nil, fmt.Errorf("error while reading node name: NODE_NAME environment variable not set")
	} else {
		meta.NodeName = nodeName
	}

	return meta, nil
}
