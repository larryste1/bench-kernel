// C kernel — Conway B3/S23, flat array, ping-pong buffers, precomputed neighbor table.
//
// CLI: kernel-c <rows> <cols> <seed-file> <steps> <output-file>
//
// Reads seed-file (raw binary). Computes neighbor index table (int32).
// Runs <steps> generations. Writes elapsed microseconds to output-file.
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static int32_t *calc_neighbors(int rows, int cols) {
    static const int8_t dirs[8][2] = {
        {-1,-1}, {-1,0}, {-1,1},
        {0,-1},          {0,1},
        {1,-1},  {1,0},  {1,1}
    };
    int total = rows * cols;
    int32_t *ni = malloc(total * 8 * sizeof(int32_t));
    if (!ni) return NULL;
    for (int r = 0; r < rows; r++) {
        for (int c = 0; c < cols; c++) {
            int base = (r * cols + c) * 8;
            for (int k = 0; k < 8; k++) {
                int nr = (r + dirs[k][0] + rows) % rows;
                int nc = (c + dirs[k][1] + cols) % cols;
                ni[base + k] = nr * cols + nc;
            }
        }
    }
    return ni;
}

static void step_one(uint8_t *cur, uint8_t *next, int32_t *ni, int total) {
    for (int i = 0; i < total; i++) {
        int count = 0;
        int base = i * 8;
        for (int k = 0; k < 8; k++) {
            count += cur[ni[base + k]];
        }
        if (cur[i]) {
            next[i] = (count == 2 || count == 3) ? 1 : 0;
        } else {
            next[i] = (count == 3) ? 1 : 0;
        }
    }
}

int main(int argc, char **argv) {
    if (argc != 6) {
        fprintf(stderr, "usage: %s <rows> <cols> <seed-file> <steps> <output-file>\n", argv[0]);
        return 1;
    }
    int rows = atoi(argv[1]);
    int cols = atoi(argv[2]);
    int steps = atoi(argv[4]);
    if (rows <= 0 || cols <= 0 || steps <= 0) {
        fprintf(stderr, "bad args\n");
        return 1;
    }
    int total = rows * cols;

    // Read seed.
    FILE *f = fopen(argv[3], "rb");
    if (!f) { perror("seed"); return 1; }
    uint8_t *cur = malloc(total);
    uint8_t *next = malloc(total);
    if (!cur || !next) { fprintf(stderr, "oom\n"); return 1; }
    size_t n = fread(cur, 1, total, f);
    fclose(f);
    if ((int)n != total) { fprintf(stderr, "seed short read\n"); return 1; }
    memcpy(next, cur, total);

    // Precompute neighbors.
    int32_t *ni = calc_neighbors(rows, cols);
    if (!ni) { fprintf(stderr, "neighbor oom\n"); return 1; }

    // Benchmark.
    struct timespec t0, t1;
    clock_gettime(CLOCK_MONOTONIC, &t0);
    for (int s = 0; s < steps; s++) {
        step_one(cur, next, ni, total);
        // Swap buffers.
        uint8_t *tmp = cur; cur = next; next = tmp;
    }
    clock_gettime(CLOCK_MONOTONIC, &t1);
    long us = (t1.tv_sec - t0.tv_sec) * 1000000L + (t1.tv_nsec - t0.tv_nsec) / 1000L;

    // Write output.
    f = fopen(argv[5], "w");
    if (!f) { perror("output"); return 1; }
    fprintf(f, "%ld\n", us);
    fclose(f);

    free(cur);
    free(next);
    free(ni);
    return 0;
}
