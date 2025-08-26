/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"flag"
	"fmt"
	"github.com/spf13/cobra"
	"path/filepath"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		var kubeconfig *string
		if home := homedir.HomeDir(); home != "" {
			kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "absolute path to kubeconfig")
		}
		flag.Parse()

		config, _ := clientcmd.BuildConfigFromFlags("", *kubeconfig)
		clientset, _ := kubernetes.NewForConfig(config)

		podsClient := clientset.CoreV1().Pods("default")

		fmt.Println("Updating pod...")
		for i := 0; i < 3; i++ {
			pod, err := podsClient.Get(context.TODO(), "demo-pod", metav1.GetOptions{})
			if err != nil {
				panic(err)
			}
			pod.Labels["version"] = "v2"

			_, err = podsClient.Update(context.TODO(), pod, metav1.UpdateOptions{})
			if err == nil {
				break
			}
			time.Sleep(1 * time.Second)
		}
		fmt.Println("Updated demo-pod with label version=v2")
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// updateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// updateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
