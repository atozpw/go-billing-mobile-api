package whatsapp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type PaymentMessage struct {
	CustomerNo   string
	CustomerName string
	BillPeriod   string
	TrxDate      string
	TrxAmount    string
	Fee          string
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func FormatPaymentMessage(msg PaymentMessage) string {
	var b strings.Builder
	b.WriteString("Pelanggan Yth.\n")
	b.WriteString("Terima kasih telah melakukan pembayaran rekening air.\n")
	b.WriteString("Pada tanggal " + msg.TrxDate + ".\n")
	b.WriteString("Untuk nomor pelanggan " + msg.CustomerNo + ", atas nama " + msg.CustomerName + ".\n\n")
	b.WriteString("Dengan rincian:\n")
	b.WriteString(msg.BillPeriod)
	b.WriteString("Biaya Layanan: Rp" + msg.Fee + "\n")
	b.WriteString("Total Pembayaran: Rp" + msg.TrxAmount)
	return b.String()
}

func (c *Client) SendText(ctx context.Context, number, message string) error {
	return c.postMultipart(ctx, "/send-text", [][2]string{
		{"number", number},
		{"message", message},
	})
}

func (c *Client) SendFileFromURL(ctx context.Context, number, fileURL, filename, caption string) error {
	return c.postMultipart(ctx, "/send-file-from-url", [][2]string{
		{"number", number},
		{"file", fileURL},
		{"filename", filename},
		{"caption", caption},
	})
}

func (c *Client) SendImageFromURL(ctx context.Context, number, imageURL, caption string) error {
	return c.postMultipart(ctx, "/send-image-from-url", [][2]string{
		{"number", number},
		{"url", imageURL},
		{"caption", caption},
	})
}

func (c *Client) postMultipart(ctx context.Context, path string, fields [][2]string) error {
	if c.baseURL == "" {
		return fmt.Errorf("whatsapp endpoint is not configured")
	}

	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	for _, field := range fields {
		if err := writer.WriteField(field[0], field[1]); err != nil {
			return err
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("whatsapp gateway returned status %d: %s", res.StatusCode, string(respBody))
	}

	return nil
}
