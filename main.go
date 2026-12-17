package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type CepChannel struct {
	Service    string
	Cep        string
	Logradouro string
	Bairro     string
	Cidade     string
	Estado     string
}

type ViaCEP struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
	Erro        string `json:"erro"`
}

type BrasilAPI struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
	Ibge         IBGE   `json:"ibge"`
}

type IBGE struct {
	City  string `json:"city"`
	State string `json:"state"`
}

func main() {
	ch := make(chan CepChannel, 2)

	if len(os.Args) < 2 {
		fmt.Println("Por favor, informe o CEP")
		os.Exit(1)
	}

	cep := os.Args[1]

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	go func() {
		viaCepResult, err := GetViaCep(ctx, cep)
		if err != nil {
			return
		}
		result := CepChannel{
			Service:    "ViaCEP",
			Cep:        viaCepResult.Cep,
			Logradouro: viaCepResult.Logradouro,
			Bairro:     viaCepResult.Bairro,
			Cidade:     viaCepResult.Localidade,
			Estado:     viaCepResult.Uf,
		}
		ch <- result
	}()

	go func() {
		brasilApiResult, err := GetBrasilApi(ctx, cep)
		if err != nil {
			return
		}
		result := CepChannel{
			Service:    "BrasilAPI",
			Cep:        brasilApiResult.Cep,
			Logradouro: brasilApiResult.Street,
			Bairro:     brasilApiResult.Neighborhood,
			Cidade:     brasilApiResult.City,
			Estado:     brasilApiResult.State,
		}
		ch <- result
	}()

	select {
	case result := <-ch:
		fmt.Printf("Recebido de %s os dados do CEP: %s \n%s, %s - %s - %s\n", result.Service, FormatarCep(result.Cep), result.Logradouro, result.Bairro, result.Cidade, result.Estado)
	case <-ctx.Done():
		fmt.Printf("Timeout: as APIs não responderam a tempo")
		os.Exit(1)
	}
}

func GetViaCep(ctx context.Context, cep string) (*ViaCEP, error) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%v/json/", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar a requisição: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao chamar a API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API respondeu com status %d", resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler a resposta: %w", err)
	}

	var data ViaCEP
	err = json.Unmarshal(responseBody, &data)
	if err != nil {
		return nil, fmt.Errorf("erro ao converter a resposta: %w", err)
	}

	if data.Erro == "true" {
		return nil, errors.New("CEP inexistente")
	}

	return &data, nil
}

func GetBrasilApi(ctx context.Context, cep string) (*BrasilAPI, error) {
	time.Sleep(time.Second * 2)
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%v", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar a requisição: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao chamar a API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API respondeu com status %d", resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler a resposta: %w", err)
	}

	var data BrasilAPI
	err = json.Unmarshal(responseBody, &data)
	if err != nil {
		return nil, fmt.Errorf("erro ao converter a resposta: %w", err)
	}

	return &data, nil
}

func FormatarCep(cep string) string {
	c := strings.ReplaceAll(cep, "-", "")
	first := c[:5]
	second := c[5:]

	return fmt.Sprintf("%s-%s", first, second)
}
