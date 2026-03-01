package app

import (
	"fmt"
	"net"

	"github.com/urfave/cli"
)

// Gerar vai retornar a aplicação de linha de comando pronto para ser executada
func Gerar() *cli.App {
	app := cli.NewApp()
	app.Name = "Aplicação de Linha de Comando"
	app.Usage = "Busca IPs e Nomes de Servidor"

	flags := []cli.Flag{
		cli.StringFlag{
			Name:  "host",
			Value: "devbook.com.br",
		},
	}

	app.Commands = []cli.Command{
		{
			Name:   "ip",
			Usage:  "Busca IPs e Nomes de Servidor",
			Flags:  flags,
			Action: buscarIps,
		},
		{
			Name:   "servidores",
			Usage:  "Busca de Servidor",
			Flags:  flags,
			Action: buscaServidores,
		},
	}
	return app
}

func buscarIps(c *cli.Context) error {
	host := c.String("host")
	ips, erro := net.LookupIP(host)
	if erro != nil {
		return erro
	}

	for _, ip := range ips {
		fmt.Println(ip)
	}
	return nil
}

func buscaServidores(c *cli.Context) error {
	host := c.String("host")

	servidores, erro := net.LookupNS(host)
	if erro != nil {
		return erro
	}

	for _, servidor := range servidores {
		fmt.Println(servidor.Host)
	}
	return nil
}
