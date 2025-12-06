// pkg/cluster/version_check.go
package cluster

import (
    "context"
    "fmt"
    "time"

    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/labels"
    "k8s.io/apimachinery/pkg/runtime/schema"
    "k8s.io/client-go/discovery"
    "k8s.io/client-go/dynamic"
    "k8s.io/client-go/rest"
)

func DetectHarvester(cfg *rest.Config) (bool, string, error) {
    dclient, err := discovery.NewDiscoveryClientForConfig(cfg)
    if err != nil {
        return false, "", fmt.Errorf("creating discovery client: %w", err)
    }

    groups, err := dclient.ServerGroups()
    if err != nil {
        return false, "", fmt.Errorf("listing API groups: %w", err)
    }

    harvesterGroup := ""
    for _, g := range groups.Groups {
        if g.Name == "harvesterhci.io" {
            harvesterGroup = g.Name
            break
        }
    }

    if harvesterGroup == "" {
        // fallback: check CRDs
        prefs, err := dclient.ServerPreferredResources()
        if err != nil {
            return false, "", nil
        }

        for _, list := range prefs {
            for _, r := range list.APIResources {
                if r.Name == "virtualmachines" {
                    harvesterGroup = list.GroupVersion
                    break
                }
            }
            if harvesterGroup != "" {
                break
            }
        }
    }

    if harvesterGroup == "" {
        return false, "", nil
    }

    // detect groupVersion
    gv, err := getHarvesterGroupVersion(dclient, harvesterGroup)
    if err != nil {
        return true, "", nil
    }

    return true, gv, nil
}

func getHarvesterGroupVersion(dc *discovery.DiscoveryClient, group string) (string, error) {
    grps, err := dc.ServerGroups()
    if err != nil {
        return "", err
    }

    for _, g := range grps.Groups {
        if g.Name == group {
            if len(g.Versions) > 0 {
                return fmt.Sprintf("%s/%s", group, g.PreferredVersion.Version), nil
            }
        }
    }

    prefs, err := dc.ServerPreferredResources()
    if err != nil {
        return "", err
    }

    for _, l := range prefs {
        if len(l.GroupVersion) > len(group) && l.GroupVersion[:len(group)] == group {
            return l.GroupVersion, nil
        }
    }

    return "", fmt.Errorf("no version found for Harvester group %s", group)
}

