/* SPDX-License-Identifier: Apache-2.0 */

/* The same contract as probe/main.go, for the C reference: 48 kHz only.
   Usage: probe FILE.f32... */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "rnnoise.h"

int main(int argc, char **argv) {
  int n = rnnoise_get_frame_size();
  float *x = malloc(n * sizeof(float));
  for (int i = 1; i < argc; i++) {
    char path[4096];
    size_t base = strlen(argv[i]) - 4;
    FILE *in = fopen(argv[i], "rb");
    snprintf(path, sizeof(path), "%.*s.out", (int)base, argv[i]);
    FILE *out = fopen(path, "wb");
    snprintf(path, sizeof(path), "%.*s.vad", (int)base, argv[i]);
    FILE *vad = fopen(path, "wb");
    if (!in || !out || !vad) {
      perror(argv[i]);
      return 1;
    }
    DenoiseState *st = rnnoise_create(NULL);
    while (fread(x, sizeof(float), n, in) == (size_t)n) {
      float p = rnnoise_process_frame(st, x, x);
      fwrite(x, sizeof(float), n, out);
      fwrite(&p, sizeof(float), 1, vad);
    }
    rnnoise_destroy(st);
    fclose(in);
    fclose(out);
    fclose(vad);
  }
  free(x);
  return 0;
}
