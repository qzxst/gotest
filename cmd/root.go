package cmd

import (
	"fmt"
	"os"

	"gotest/config"
	"gotest/internal/server"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gotest",
	Short: "A brief description of your application",
	Long:  `A longer description of your application`,
	Run: func(cmd *cobra.Command, args []string) {
		// 初始化配置
		if err := config.InitConfig(); err != nil {
			fmt.Printf("Failed to initialize config: %v\n", err)
			os.Exit(1)
		}

		// 创建并初始化服务器
		srv := server.NewServer()
		srv.Initialize()

		// 启动服务器
		if err := srv.Run(); err != nil {
			fmt.Printf("Server failed to start: %v\n", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
