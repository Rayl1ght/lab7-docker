package main

import (
    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
    "net/http"
    "os"
)

func getRoot(c echo.Context) error {
    hostname, err := os.Hostname()
    if err != nil {
        return c.String(http.StatusOK, "Hello, World!\nError:"+err.Error())
    }
    return c.String(http.StatusOK, "Hello, World!\nHostname:"+hostname)
}

func main() {
    e := echo.New()

    e.Use(middleware.Logger())
    e.Use(middleware.Recover())

    e.GET("/", getRoot)

    e.Logger.Fatal(e.Start(":8079"))
}