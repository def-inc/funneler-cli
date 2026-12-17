package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

func newProductsCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: "products", Short: "Manage products and prices"}
	root.AddCommand(newProductListCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newProductShowCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newProductCreateCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newProductUpdateCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newProductDeleteCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newPricesCommand(baseURL, profile, jsonEnabled))
	return root
}

func newProductListCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	return newProductRequestCommand("list", http.MethodGet, "/products", baseURL, profile, jsonEnabled, 0, "products list")
}

func newProductShowCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	cmd := newProductRequestCommand("show", http.MethodGet, "/products", baseURL, profile, jsonEnabled, 0, "product show")
	cmd.Flags().Int64Var(&id, "id", 0, "Product ID")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runProductRequest(cmd, http.MethodGet, fmt.Sprintf("/products/%d", id), baseURL(), profile(), jsonEnabled(), nil, "product show")
	}
	return cmd
}

func newProductCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var name string
	var gateway int64
	var amount int
	var priceName, planType, intervalUnit string
	var intervalQuantity, trialDays int
	cmd := &cobra.Command{Use: "create", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("provide --name")
		}
		price := map[string]any{"name": priceName, "amount": amount, "plan_type": planType}
		if intervalUnit != "" {
			price["subscription_interval_unit"] = intervalUnit
		}
		if intervalQuantity > 0 {
			price["subscription_interval_quantity"] = intervalQuantity
		}
		if trialDays > 0 {
			price["trial_period_days"] = trialDays
		}
		payload := map[string]any{"name": name, "prices": []any{price}}
		if gateway > 0 {
			payload["payment_gateway_id"] = gateway
		}
		return runProductRequest(cmd, http.MethodPost, "/products", baseURL(), profile(), jsonEnabled(), payload, "product create")
	}}
	cmd.Flags().StringVar(&name, "name", "", "Product name")
	cmd.Flags().Int64Var(&gateway, "payment-gateway-id", 0, "Payment gateway ID")
	cmd.Flags().StringVar(&priceName, "price-name", "初期価格", "Initial price name")
	cmd.Flags().IntVar(&amount, "amount", 0, "Initial price amount in yen")
	cmd.Flags().StringVar(&planType, "plan-type", "free", "Initial price type: onetime, subscription, or free")
	cmd.Flags().StringVar(&intervalUnit, "subscription-interval-unit", "", "Subscription interval unit")
	cmd.Flags().IntVar(&intervalQuantity, "subscription-interval-quantity", 0, "Subscription interval quantity")
	cmd.Flags().IntVar(&trialDays, "trial-period-days", 0, "Trial period in days")
	return cmd
}

func newProductUpdateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	var name string
	cmd := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 || strings.TrimSpace(name) == "" {
			return fmt.Errorf("provide a positive --id and --name")
		}
		return runProductRequest(cmd, http.MethodPatch, fmt.Sprintf("/products/%d", id), baseURL(), profile(), jsonEnabled(), map[string]any{"name": name}, "product update")
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "Product ID")
	cmd.Flags().StringVar(&name, "name", "", "Product name")
	return cmd
}

func newProductDeleteCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	cmd := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runProductRequest(cmd, http.MethodDelete, fmt.Sprintf("/products/%d", id), baseURL(), profile(), jsonEnabled(), nil, "product delete")
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "Product ID")
	return cmd
}

func newPricesCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: "prices", Short: "Manage product prices"}
	var productID int64
	list := &cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if productID <= 0 {
			return fmt.Errorf("provide a positive --product-id")
		}
		return runProductRequest(cmd, http.MethodGet, fmt.Sprintf("/products/%d/prices", productID), baseURL(), profile(), jsonEnabled(), nil, "prices list")
	}}
	list.Flags().Int64Var(&productID, "product-id", 0, "Product ID")
	root.AddCommand(list)
	root.AddCommand(newPriceCreateCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newPriceUpdateCommand(baseURL, profile, jsonEnabled))
	return root
}

func newPriceCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var productID, amount, intervalQuantity, trialDays int64
	var name, planType, intervalUnit string
	cmd := &cobra.Command{Use: "create", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if productID <= 0 || strings.TrimSpace(name) == "" {
			return fmt.Errorf("provide a positive --product-id and --name")
		}
		return runProductRequest(cmd, http.MethodPost, fmt.Sprintf("/products/%d/prices", productID), baseURL(), profile(), jsonEnabled(), pricePayload(name, amount, planType, intervalUnit, intervalQuantity, trialDays), "price create")
	}}
	addPriceFlags(cmd, &name, &amount, &planType, &intervalUnit, &intervalQuantity, &trialDays)
	cmd.Flags().Int64Var(&productID, "product-id", 0, "Product ID")
	return cmd
}

var validUUID = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func newPriceUpdateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var amount, intervalQuantity, trialDays int64
	var uuid, name, planType, intervalUnit string
	cmd := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if !validUUID.MatchString(uuid) {
			return fmt.Errorf("provide a valid --uuid")
		}
		payload := map[string]any{}
		if cmd.Flags().Changed("name") {
			payload["name"] = name
		}
		if cmd.Flags().Changed("amount") {
			payload["amount"] = amount
		}
		if cmd.Flags().Changed("plan-type") {
			payload["plan_type"] = planType
		}
		if cmd.Flags().Changed("subscription-interval-unit") {
			payload["subscription_interval_unit"] = intervalUnit
		}
		if cmd.Flags().Changed("subscription-interval-quantity") {
			payload["subscription_interval_quantity"] = intervalQuantity
		}
		if cmd.Flags().Changed("trial-period-days") {
			payload["trial_period_days"] = trialDays
		}
		if len(payload) == 0 {
			return fmt.Errorf("provide at least one price field to update")
		}
		return runProductRequest(cmd, http.MethodPatch, "/prices/"+uuid, baseURL(), profile(), jsonEnabled(), payload, "price update")
	}}
	addPriceFlags(cmd, &name, &amount, &planType, &intervalUnit, &intervalQuantity, &trialDays)
	cmd.Flags().StringVar(&uuid, "uuid", "", "Price UUID")
	return cmd
}

func addPriceFlags(cmd *cobra.Command, name *string, amount *int64, planType, intervalUnit *string, intervalQuantity, trialDays *int64) {
	cmd.Flags().StringVar(name, "name", "", "Price name")
	cmd.Flags().Int64Var(amount, "amount", 0, "Amount in yen")
	cmd.Flags().StringVar(planType, "plan-type", "free", "Price type: onetime, subscription, or free")
	cmd.Flags().StringVar(intervalUnit, "subscription-interval-unit", "", "Subscription interval unit")
	cmd.Flags().Int64Var(intervalQuantity, "subscription-interval-quantity", 0, "Subscription interval quantity")
	cmd.Flags().Int64Var(trialDays, "trial-period-days", 0, "Trial period in days")
}

func pricePayload(name string, amount int64, planType, intervalUnit string, intervalQuantity, trialDays int64) map[string]any {
	payload := map[string]any{"name": name, "amount": amount, "plan_type": planType}
	if intervalUnit != "" {
		payload["subscription_interval_unit"] = intervalUnit
	}
	if intervalQuantity > 0 {
		payload["subscription_interval_quantity"] = intervalQuantity
	}
	if trialDays > 0 {
		payload["trial_period_days"] = trialDays
	}
	return payload
}

func newProductRequestCommand(use, method, path string, baseURL, profile func() string, jsonEnabled func() bool, _ int64, action string) *cobra.Command {
	return &cobra.Command{Use: use, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return runProductRequest(cmd, method, path, baseURL(), profile(), jsonEnabled(), nil, action)
	}}
}

func runProductRequest(cmd *cobra.Command, method, path, baseURL, profile string, jsonEnabled bool, payload map[string]any, action string) error {
	data, err := callAPI(cmd, baseURL, profile, method, path, action, payload)
	if err != nil {
		return err
	}
	if jsonEnabled {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), strings.Title(strings.ReplaceAll(action, "-", " "))+" completed")
	return err
}
