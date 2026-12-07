#!/bin/sh
# Exemplos de uso do ARA 310.
# Rode da raiz do projeto (depois de `make`):
#   sh examples/exemplos.sh

BIN=./bin/ara310

"$BIN" "distancia de (0,0) a (3,4)"
echo
"$BIN" "area do triangulo (0,0) (4,0) (0,3)"
echo
"$BIN" "hull de (0,0) (1,1) (2,0) (1,2)"
echo
"$BIN" "ponto (1,1) dentro do poligono (0,0) (4,0) (4,4) (0,4)"
echo
"$BIN" "area do circulo raio 5"
echo
"$BIN" "intersecao dos circulos (0,0) r 5 e (6,0) r 5"
echo
"$BIN" "area do poligono (0,0) (4,0) (4,4) (0,4)"
echo
"$BIN" "rotacao do ponto (1,0) de 90 graus"
