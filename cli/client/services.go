package client

import (
	"encoding/json"
	"fmt"
	"io"
	nethttp "net/http"
	"strings"
)

func (c *Client) ListServices(environmentID string) ([]*AppService, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/environments/%s/services", environmentID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list services (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []*AppService `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) CreateService(service *AppService) (*AppService, error) {
	if service == nil || strings.TrimSpace(service.EnvironmentID) == "" {
		return nil, fmt.Errorf("service and environmentId are required to create a service")
	}

	resp, err := c.sendRequest("POST", fmt.Sprintf("/environments/%s/services", service.EnvironmentID), service)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusCreated && resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create service (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data *AppService `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) GetService(id string) (*AppService, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/services/%s", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get service (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data *AppService `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) DeleteService(id string) error {
	resp, err := c.sendRequest("DELETE", fmt.Sprintf("/services/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK && resp.StatusCode != nethttp.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete service (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
