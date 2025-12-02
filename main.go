package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"menu/analizadores"
	"regexp"
	"strings"
)
func main(){
	fmt.Println("Leyendo archivo textoEntrada.txt")
	data , err := ioutil.ReadFile("textoEntrada.txt")
	if err != nil {
		log.Fatal(err)
	}
	dataString := string(data)
	var arregloPalabras []string
	
	palabras := strings.Fields(dataString)
	
	fmt.Println("Palabras de entrada:")
		for _, palabra := range palabras {
			arregloPalabras = append(arregloPalabras, palabra)
		}
fmt.Println(arregloPalabras)
fmt.Println("--------------------------------------------")

	fmt.Println("Leyendo archivo diccionario.txt")
	diccionario, err := ioutil.ReadFile("diccionario.txt")
	if err != nil {
		log.Fatal(err)
	}
	diccionarioString := string(diccionario)
	var arregloDiccionario []string
	var arregloTokens []string

	palabrasDiccionario := strings.Fields(diccionarioString)
	
	fmt.Println("Palabras en diccionario:")
	for _, palabra := range palabrasDiccionario {
		arregloDiccionario = append(arregloDiccionario, palabra)
	}
fmt.Println(arregloDiccionario)

		for i := 0; i < len(palabrasDiccionario); i+=2 {
			arregloTokens = append(arregloTokens, palabrasDiccionario[i+1])
		}
	
	
	fmt.Println("Tokens extraídos:")
	fmt.Println(arregloTokens)

	fmt.Println("--------------------------------------------")

	var palabrasValidas []string
	var regexPalabrasInvalidas = regexp.MustCompile(`[^a-z]+`)
	var regexPalabrasDiccionario = regexp.MustCompile("^(si|sino|mientras|repite|hasta|inicio|fin|imprimir)$")
var todosTokens []string
var todosLexemas []string

	for i := 0; i < len(arregloPalabras); i++ {
    palabra := arregloPalabras[i]

    if regexPalabrasInvalidas.MatchString(palabra) {
        fmt.Printf("Token: ERROR_LEXICO   Lexema: %s\n", palabra)
        todosTokens = append(todosTokens, "ERROR_LEXICO")
        todosLexemas = append(todosLexemas, palabra)
        continue
    }

    if regexPalabrasDiccionario.MatchString(palabra) {
        for j := 0; j < len(arregloDiccionario); j++ {
            if palabra == arregloDiccionario[j] {
                fmt.Printf("Token: %s   Lexema: %s\n", arregloTokens[j/2], palabra)
                todosTokens = append(todosTokens, arregloTokens[j/2])
                todosLexemas = append(todosLexemas, palabra)
                break
            }
        }
        palabrasValidas = append(palabrasValidas, palabra)
    } else {
        fmt.Printf("Token: IDENTIFICADOR   Lexema: %s\n", palabra)
        todosTokens = append(todosTokens, "IDENTIFICADOR")
        todosLexemas = append(todosLexemas, palabra)
    }
}

	analizadores.GuardarTokensEnArchivo(todosTokens, todosLexemas)
	/*
	fmt.Println("--------------------------------------------")
	fmt.Print("Arreglo de palabras con error lexico:  ")
	fmt.Println(palabrasInvalidas)
	fmt.Print("Arreglo de palabras con IDENTIFICADOR:  ")
	fmt.Println(palabrasIdentificador)
	fmt.Print("Arreglo de palabras validas (PALABRAS CLAVE):  ")
	fmt.Println(palabrasValidas)
	fmt.Print("Arreglo de tokens encontrados:  ")
	fmt.Println(tokensEncontrados)
	*/
}