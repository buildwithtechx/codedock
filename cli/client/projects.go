package client

import (
	"encoding/json"
	"fmt"
	"io"
	nethttp "net/http"
)

func (c *Client) ListProjects() ([]*ProjectConfig, error) {
	const pageSize = 100
	var all []*ProjectConfig
	for page := 1; page <= 100; page++ {
		path := fmt.Sprintf("/projects?page=%d&limit=%d", page, pageSize)
		resp, err := c.sendRequest("GET", path, nil)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != nethttp.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return nil, fmt.Errorf("failed to list projects (status %d): %s", resp.StatusCode, string(body))
		}

		var result struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		if len(result.Data) == 0 || string(result.Data) == "null" {
			break
		}
		if result.Data[0] == '[' {
			var list []*ProjectConfig
			if err := json.Unmarshal(result.Data, &list); err != nil {
				return nil, err
			}
			return list, nil
		}
		var paginated struct {
			Records    []*ProjectConfig `json:"records"`
			Items      []*ProjectConfig `json:"items"`
			Projects   []*ProjectConfig `json:"projects"`
			TotalPages int              `json:"totalPages"`
		}
		if err := json.Unmarshal(result.Data, &paginated); err != nil {
			return nil, err
		}
		var pageItems []*ProjectConfig
		switch {
		case paginated.Records != nil:
			pageItems = paginated.Records
		case paginated.Items != nil:
			pageItems = paginated.Items
		case paginated.Projects != nil:
			pageItems = paginated.Projects
		}
		all = append(all, pageItems...)
		if paginated.TotalPages <= 0 || page >= paginated.TotalPages || len(pageItems) == 0 {
			break
		}
	}
	if all == nil {
		return []*ProjectConfig{}, nil
	}
	return all, nil
}

func (c *Client) CreateProject(req *CreateProjectRequest) (*ProjectConfig, error) {
	resp, err := c.sendRequest("POST", "/projects", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusCreated && resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create project (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data *ProjectConfig `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) GetProject(id string) (*ProjectConfig, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/projects/%s", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get project (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data *ProjectConfig `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) DeleteProject(id string) error {
	resp, err := c.sendRequest("DELETE", fmt.Sprintf("/projects/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK && resp.StatusCode != nethttp.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete project (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *Client) ListRouteProtection(projectID string) ([]*RouteProtectionStatus, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/projects/%s/route-protection", projectID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list route protection (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []*RouteProtectionStatus `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) ChangeRouteProtection(projectID string, input *RouteProtectionInput) (*RouteProtectionStatus, error) {
	resp, err := c.sendRequest("POST", fmt.Sprintf("/projects/%s/route-protection", projectID), input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to update route protection (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data *RouteProtectionStatus `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}
