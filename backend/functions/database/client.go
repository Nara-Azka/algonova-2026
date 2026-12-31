package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"ai-tool-builder/functions/common"
)

func SelectOne(table, column, id, fields string, out any) error {
	q := url.Values{}
	q.Set(column, "eq."+id)
	q.Set("select", fields)
	data, status, err := SupabaseRequest("GET", "/rest/v1/"+table, q, nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("gagal membaca %s: %s", table, data)
	}
	return json.Unmarshal(data, out)
}

func WriteRow(method, table, column, id string, body map[string]any) error {
	q := url.Values{}
	if column != "" {
		q.Set(column, "eq."+id)
	}
	data, status, err := SupabaseRequest(method, "/rest/v1/"+table, q, body)
	if err == nil && (status < 200 || status >= 300) {
		err = fmt.Errorf("gagal menulis %s: %s", table, data)
	}
	return err
}

func supabaseBase() string {
	return strings.TrimRight(common.GetEnv("SUPABASE_URL"), "/")
}

func supabaseKey() string {
	return common.GetEnv("SUPABASE_SERVICE_ROLE_KEY")
}

func supabaseReady() error {
	if supabaseBase() == "" {
		err := fmt.Errorf("SUPABASE_URL belum diisi")
		fmt.Println("err: ", err)
		return err
	}
	if supabaseKey() == "" {
		err := fmt.Errorf("SUPABASE_SERVICE_ROLE_KEY belum diisi")
		fmt.Println("err: ", err)
		return err
	}
	return nil
}

func SupabaseRequest(method, path string, query url.Values, body any) ([]byte, int, error) {
	if err := supabaseReady(); err != nil {
		return nil, 0, err
	}
	u := supabaseBase() + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			fmt.Println("err: ", err)
			return nil, 0, err
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, u, reader)
	if err != nil {
		fmt.Println("err: ", err)
		return nil, 0, err
	}
	req.Header.Set("apikey", supabaseKey())
	req.Header.Set("Authorization", "Bearer "+supabaseKey())
	req.Header.Set("Content-Type", "application/json")
	if method == "POST" || method == "PATCH" || method == "PUT" {
		req.Header.Set("Prefer", "return=representation")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("err: ", err)
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("err: ", err)
		return nil, resp.StatusCode, err
	}
	return data, resp.StatusCode, nil
}
