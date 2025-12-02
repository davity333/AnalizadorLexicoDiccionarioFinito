package analizadores

import (
    "fmt"
    "os"
)

func GuardarTokensEnArchivo(tokens []string, lexemas []string) {
    // Crear el archivo
    file, err := os.Create("tokens_salida.txt")
    if err != nil {
        fmt.Println("Error al crear el archivo:", err)
        return
    }
    defer file.Close()

    // Escribir encabezado
    fmt.Fprintf(file, "| %-15s | %-10s |\n", "Token", "Lexema")
    fmt.Fprintf(file, "|-----------------|------------|\n")

    // Escribir cada par Token–Lexema
    for i := 0; i < len(tokens); i++ {
        fmt.Fprintf(file, "| %-15s | %-10s |\n", tokens[i], lexemas[i])
    }
    fmt.Fprintf(file, "|-----------------|------------|\n")

    fmt.Println("Archivo tokens_salida.txt generado correctamente.")
}
