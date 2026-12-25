package client

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	nethttp "net/http"
	"os"
	"path/filepath"
)

type ArchiveDeployResult struct {
	ContainerID string `json:"containerId"`
	AppID       string `json:"appId"`
	AppName     string `json:"appName"`
}

func (c *Client) TriggerDeployment(serviceID string) (*Deployment, error) {
	resp, err := c.sendRequest("POST", fmt.Sprintf("/services/%s/deploy", serviceID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to trigger deployment (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data *Deployment `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (c *Client) DeployArchive(projectID, appName, archivePath string) (*ArchiveDeployResult, error) {
	file, err := os.Open(archivePath)
	if err != nil {
		return nil, fmt.Errorf("failed opening archive: %w", err)
	}

	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	req, err := nethttp.NewRequest("POST", c.BaseURL+"/api/deploy/archive", pr)
	if err != nil {
		pr.CloseWithError(err)
		pw.CloseWithError(err)
		file.Close()
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	go func() {
		defer file.Close()
		defer pw.Close()

		_ = writer.WriteField("projectId", projectID)
		if appName != "" {
			_ = writer.WriteField("name", appName)
		}

		part, err := writer.CreateFormFile("file", filepath.Base(archivePath))
		if err != nil {
			pw.CloseWithError(fmt.Errorf("failed creating form file: %w", err))
			return
		}
		if _, err := io.Copy(part, file); err != nil {
			pw.CloseWithError(fmt.Errorf("failed copying archive content: %w", err))
			return
		}
		writer.Close()
	}()

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("archive deploy request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK && resp.StatusCode != nethttp.StatusCreated {
		respBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("deploy archive failed (status %d): %s", resp.StatusCode, string(respBytes))
	}

	var res struct {
		Data *ArchiveDeployResult `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	return res.Data, nil
}

func (c *Client) ListDeployments(serviceID string) ([]Deployment, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/services/%s/deployments?limit=100", serviceID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list deployments (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var list []Deployment
	if err := json.Unmarshal(result.Data, &list); err == nil {
		if list == nil {
			return []Deployment{}, nil
		}
		return list, nil
	}

	var paged struct {
		Items []Deployment `json:"items"`
	}
	if err := json.Unmarshal(result.Data, &paged); err != nil {
		return nil, fmt.Errorf("decode deployments response: %w", err)
	}
	if paged.Items == nil {
		return []Deployment{}, nil
	}
	return paged.Items, nil
}

func (c *Client) GetDeploymentLogs(deploymentID string) (string, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/deployments/%s/logs", deploymentID), nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to fetch logs (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	var raw string
	if err := json.Unmarshal(result.Data, &raw); err == nil {
		return raw, nil
	}

	var payload struct {
		BuildLogs string `json:"buildLogs"`
		Logs      string `json:"logs"`
	}
	if err := json.Unmarshal(result.Data, &payload); err != nil {
		return "", fmt.Errorf("decode deployment logs response: %w", err)
	}
	if payload.BuildLogs != "" {
		return payload.BuildLogs, nil
	}
	return payload.Logs, nil
}

func (c *Client) GetServiceMetrics(serviceID string) ([]ServiceMetric, error) {
	resp, err := c.sendRequest("GET", fmt.Sprintf("/services/%s/metrics", serviceID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to fetch metrics (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []ServiceMetric `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}
