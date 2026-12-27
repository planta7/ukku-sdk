package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/planta7/ukku-sdk/control"
)

func endpoint(raw string) (string, error) {
	if raw == "" {
		return "https://console.ukku.io", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" && u.Path != "/" ||
		u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid Control origin")
	}
	local := u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" || u.Hostname() == "localhost"
	if u.Scheme != "https" && !(local && u.Scheme == "http") {
		return "", errors.New("HTTPS required")
	}
	return strings.TrimSuffix(raw, "/"), nil
}

func products(ctx context.Context) error {
	token := strings.TrimSpace(os.Getenv("UKKU_OPERATOR_TOKEN"))
	id := control.UUID(strings.TrimSpace(os.Getenv("UKKU_ORGANIZATION_ID")))
	if token == "" || id == "" {
		return errors.New("missing credentials or organization")
	}
	base, err := endpoint(os.Getenv("UKKU_API_URL"))
	if err != nil {
		return err
	}
	client, err := control.NewClient(base, control.WithToken(token))
	if err != nil {
		return err
	}
	memberships, err := client.Organizations().List(ctx)
	if err != nil {
		return err
	}
	for _, membership := range memberships.Items {
		if membership.ID != id || membership.Status != control.OrganizationStatusActive {
			continue
		}
		org, err := client.Organization(id)
		if err != nil {
			return err
		}
		limit := int64(25)
		page, err := org.Products().List(ctx, control.ListProductsParams{Limit: &limit})
		if err != nil {
			return err
		}
		for i, product := range page.Items {
			if i == int(limit) {
				break
			}
			fmt.Println(product.Slug)
		}
		return nil
	}
	return errors.New("no active membership")
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	err := products(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not list products. Check your token, organization and access.")
		os.Exit(1)
	}
}
