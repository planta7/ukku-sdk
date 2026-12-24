package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/planta7/ukku-sdk/control"
)

func products(ctx context.Context, origin, token, organization string) (control.ProductPage, error) {
	if strings.TrimSpace(token) == "" || strings.TrimSpace(organization) == "" {
		return control.ProductPage{}, errors.New("missing operator or organization")
	}
	client, err := control.NewClient(origin)
	if err != nil {
		return control.ProductPage{}, err
	}
	auth := control.CallOptions{BearerToken: token}
	memberships, err := client.ListOrganizations(ctx, auth)
	if err != nil {
		return control.ProductPage{}, err
	}
	for _, org := range memberships.Items {
		if org.ID == control.UUID(organization) && org.Status == control.OrganizationStatusActive {
			return client.ListProducts(ctx, control.ListProductsParams{
				UkkuOrganization: org.ID,
				Limit:            new(int64(25)),
			}, auth)
		}
	}
	return control.ProductPage{}, errors.New("no active membership")
}

func main() {
	page, err := products(context.Background(), os.Getenv("UKKU_CONTROL_URL"),
		os.Getenv("UKKU_OPERATOR_TOKEN"), os.Getenv("UKKU_ORGANIZATION_ID"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot list products. Check your session and administrator access to the selected organization.")
		os.Exit(1)
	}
	for _, product := range page.Items {
		fmt.Println(product.Slug)
	}
}
