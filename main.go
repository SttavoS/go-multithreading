package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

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
	if len(os.Args) < 2 {
		fmt.Println("Por favor, informe o CEP")
		os.Exit(1)
	}

	cep := os.Args[1]

	viaCepResult, err := GetViaCep(cep)
	if err != nil {
		fmt.Println(err)
	}

	brasilApiResult, err := GetBrasilApi(cep)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("ViaCEP:", viaCepResult)
	fmt.Println("BrasilAPI:", brasilApiResult)
}

func GetViaCep(cep string) (*ViaCEP, error) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%v/json/", cep)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Erro ao criar a requição: %v", err)
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Erro ao chamar a API: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("API respondeu com status %v", resp.StatusCode)
		return nil, err
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Erro ao ler a resposta: %v", err)
		return nil, err
	}

	var data ViaCEP
	err = json.Unmarshal(responseBody, &data)
	if err != nil {
		log.Printf("Erro ao converter a resposta: %v", err)
		return nil, err
	}

	if data.Erro == "true" {
		log.Printf("CEP inexistente")
		return nil, err
	}

	return &data, nil
}

func GetBrasilApi(cep string) (*BrasilAPI, error) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%v", cep)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Erro ao criar a requição: %v", err)
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Erro ao chamar a API: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("API respondeu com status %v", resp.StatusCode)
		return nil, err
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Erro ao ler a resposta: %v", err)
		return nil, err
	}

	var data BrasilAPI
	err = json.Unmarshal(responseBody, &data)
	if err != nil {
		log.Printf("Erro ao converter a resposta: %v", err)
		return nil, err
	}

	return &data, nil
}
