#include <stdio.h>
#include <stdlib.h>

// TESTE 47: Detecção de Vazamento de Memória (LeakSanitizer / LSan)
// Verifica se o LeakSanitizer identifica com precisão memória alocada na Heap
// via malloc() que não foi desalocada com free() antes do término do processo,
// emitindo relatório com arquivo, linha e pilha de alocação no stderr.

void aloca_memoria_orfa(void) {
    int *bloco = (int *)malloc(64);
    if (bloco) {
        bloco[0] = 42;
        printf("Dado alocado na Heap: %d\n", bloco[0]);
    }
    // Deliberadamente não chama free(bloco) para disparar o LSan
}

int main(void) {
    printf("=== [TEST 47] Memory Leak Detection via LeakSanitizer (LSan) ===\n");
    printf("Action: Allocating heap memory without freeing and exiting...\n");
    fflush(stdout);

    aloca_memoria_orfa();

    printf("Result: Exiting main - LSan should inspect process and report leak\n");
    printf("=== END TEST 47 ===\n");
    return 0;
}
