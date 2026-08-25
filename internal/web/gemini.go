package web

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func geminiExtract(imagePath string) (string, []ChequeItem, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		if b, err := os.ReadFile(".env"); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "GEMINI_API_KEY=") {
					apiKey = strings.Trim(strings.TrimPrefix(line, "GEMINI_API_KEY="), "\"' \r\n")
					break
				}
			}
		}
		if apiKey == "" {
			return "", nil, fmt.Errorf("GEMINI_API_KEY not set")
		}
	}

	f, err := os.Open(imagePath)
	if err != nil {
		return "", nil, err
	}

	defer f.Close()

	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	mime := http.DetectContentType(buf[:n])
	
	if mime == "application/octet-stream" {
		if strings.HasSuffix(strings.ToLower(imagePath), ".png") {
			mime = "image/png"
		} else if strings.HasSuffix(strings.ToLower(imagePath), ".jpg") || strings.HasSuffix(strings.ToLower(imagePath), ".jpeg") {
			mime = "image/jpeg"
		}
	}
	f.Seek(0, io.SeekStart)
	data, err := io.ReadAll(f)
	if err != nil {
		return "", nil, err
	}
	b64 := base64.StdEncoding.EncodeToString(data)

	prompt := `You are a receipt parser for any store cheque/receipt in Uzbekistan (any store, any language). Read the date EXACTLY as printed character-for-character, do not guess or correct. If any digit is blurry or uncertain, return date as "". Extract date (dd/mm/yyyy, return as YYYY-MM-DD), each item (description cleaned, amount as integer so'm without tiyin - e.g. 44 389,00 -> 44389), and total payable amount (final sum, regardless of label: TO'LOV UCHUN, JAMI, ИТОГО, TOTAL, SUMMA). Return ONLY JSON, no markdown: {"date":"YYYY-MM-DD","items":[{"desc":"...","amount":12345}],"total":12345}. Receipt image is attached.`

	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{"parts": []map[string]interface{}{{"text": prompt}, {"inline_data": map[string]string{"mime_type": mime, "data": b64}}}},
		},
		"generationConfig": map[string]interface{}{"temperature": 0.1},
	}
	jb, err := json.Marshal(reqBody)
	if err != nil {
		return "", nil, fmt.Errorf("failed to marshal")
	}
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-3.6-flash:generateContent?key=" + apiKey

	resp, err := http.Post(url, "application/json", bytes.NewReader(jb))
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", nil, fmt.Errorf("gemini %d: %s", resp.StatusCode, string(body))
	}
	var gr struct {
		Candidates []struct {
			Content struct {
				Parts []struct{
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(body, &gr); err != nil {
		return "", nil, err
	}
	if len(gr.Candidates) == 0 || len(gr.Candidates[0].Content.Parts) == 0 {
		return "", nil, fmt.Errorf("empty gemini response: %s", string(body))
	}
	raw := gr.Candidates[0].Content.Parts[0].Text
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	
	var out struct {
		Date string `json:"date"`
		Items []struct {
			Desc string `json:"desc"`
			Amount int64 `json:"amount"`
		} `json:"items"`
		Total int64 `json:"total"`
	}

	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return "", nil, fmt.Errorf("json parse %v raw: %s", err, raw)
	}
	items := make([]ChequeItem, len(out.Items))
	
	for i, item := range out.Items {
		items[i] = ChequeItem{Description: strings.TrimSpace(item.Desc), Amount: item.Amount}
	}
	return out.Date, items, nil
}
