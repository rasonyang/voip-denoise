# Summary of samples.csv

Written by `python summary.py`; do not edit.

## Beds alone

Level in dBFS before and after, speech probability per 10 ms frame, and turns
reported by the two stand-in server VADs in 29 s.

### Input 8k-alaw

|bed|chain|before|after|p10|p50|p90|longest >= 0.5 (ms)|longest >= 0.9 (ms)|energy turns|Silero turns|
|---|---|---|---|---|---|---|---|---|---|---|
|quiet room|raw|-67.6|-67.6||||||0|0|
|quiet room|session|-67.6|-95.3|0.13|0.53|0.687|2550|0|0|0|
|quiet room|v0.2|-67.6|-96.2|0.132|0.531|0.685|2550|0|0|0|
|quiet room|v0.2-floor12|-67.6|-80.0|0.132|0.531|0.685|2550|0|0|0|
|quiet room|v0.2-48k|-67.6|-94.8|0.383|0.57|0.696|4690|0|0||
|quiet room|v0.2-little|-67.6|-94.5|0.377|0.63|0.762|6530|0|0||
|quiet room|v0.1-48k|-67.6|-103.6|0.002|0.004|0.012|0|0|0||
|quiet room|v0.1|-67.6|-75.5|0.002|0.003|0.011|0|0|0|0|
|quiet room|gtcrn|-67.6|-91.0||||||0|0|
|tv, far|raw|-51.0|-51.0||||||7|3|
|tv, far|session|-51.0|-59.1|0.017|0.603|0.98|2650|1490|0|6|
|tv, far|v0.2|-51.0|-59.1|0.017|0.601|0.98|2650|1490|0|5|
|tv, far|v0.2-floor12|-51.0|-58.2|0.017|0.601|0.98|2650|1490|0|9|
|tv, far|v0.2-48k|-51.0|-59.7|0.014|0.621|0.978|2590|1450|0||
|tv, far|v0.2-little|-51.0|-56.6|0.013|0.724|0.995|2730|990|0||
|tv, far|v0.1-48k|-51.0|-52.3|0.021|0.881|0.994|1440|870|4||
|tv, far|v0.1|-51.0|-52.6|0.044|0.89|0.996|1180|890|2|2|
|tv, far|gtcrn|-51.0|-52.0||||||5|2|
|tv, loud|raw|-39.1|-39.1||||||7|7|
|tv, loud|session|-39.1|-46.7|0.012|0.717|0.988|2770|2510|7|6|
|tv, loud|v0.2|-39.1|-46.7|0.012|0.714|0.988|2770|2510|7|5|
|tv, loud|v0.2-floor12|-39.1|-45.9|0.012|0.714|0.988|2770|2510|11|4|
|tv, loud|v0.2-48k|-39.1|-47.7|0.006|0.612|0.987|2730|1530|8||
|tv, loud|v0.2-little|-39.1|-44.1|0.005|0.76|0.995|2210|990|10||
|tv, loud|v0.1-48k|-39.1|-40.2|0.005|0.849|0.996|940|850|8||
|tv, loud|v0.1|-39.1|-40.3|0.011|0.862|0.996|960|860|8|2|
|tv, loud|gtcrn|-39.1|-39.7||||||8|2|
|talkers, far|raw|-50.2|-50.2||||||4|1|
|talkers, far|session|-50.2|-54.5|0.206|0.95|0.998|4560|1580|1|3|
|talkers, far|v0.2|-50.2|-54.5|0.201|0.95|0.998|4560|1580|1|2|
|talkers, far|v0.2-floor12|-50.2|-54.3|0.201|0.95|0.998|4560|1580|1|0|
|talkers, far|v0.2-48k|-50.2|-55.9|0.146|0.928|0.997|4510|1580|1||
|talkers, far|v0.2-little|-50.2|-53.1|0.336|0.966|0.999|4130|1620|1||
|talkers, far|v0.1-48k|-50.2|-51.2|0.206|0.957|0.997|2590|1340|4||
|talkers, far|v0.1|-50.2|-51.4|0.323|0.961|0.997|2620|1310|3|2|
|talkers, far|gtcrn|-50.2|-51.9||||||4|2|
|talkers, loud|raw|-38.3|-38.3||||||3|0|
|talkers, loud|session|-38.3|-43.8|0.232|0.923|0.997|4660|1570|7|4|
|talkers, loud|v0.2|-38.3|-43.8|0.233|0.923|0.997|4660|1570|7|4|
|talkers, loud|v0.2-floor12|-38.3|-43.4|0.233|0.923|0.997|4660|1570|7|1|
|talkers, loud|v0.2-48k|-38.3|-44.6|0.241|0.898|0.996|4550|1630|8||
|talkers, loud|v0.2-little|-38.3|-40.4|0.597|0.985|0.999|4520|2530|4||
|talkers, loud|v0.1-48k|-38.3|-39.2|0.118|0.947|0.997|1340|730|3||
|talkers, loud|v0.1|-38.3|-39.5|0.158|0.949|0.997|1350|740|3|3|
|talkers, loud|gtcrn|-38.3|-39.4||||||4|5|
|street, far|raw|-45.1|-45.1||||||1|0|
|street, far|session|-45.1|-75.8|0.031|0.324|0.648|3110|80|0|0|
|street, far|v0.2|-45.1|-75.8|0.031|0.323|0.649|3110|80|0|0|
|street, far|v0.2-floor12|-45.1|-57.3|0.031|0.323|0.649|3110|80|0|0|
|street, far|v0.2-48k|-45.1|-77.1|0.024|0.312|0.584|2500|60|0||
|street, far|v0.2-little|-45.1|-70.2|0.058|0.547|0.834|7770|70|0||
|street, far|v0.1-48k|-45.1|-69.7|0.053|0.155|0.469|590|0|0||
|street, far|v0.1|-45.1|-68.9|0.082|0.191|0.54|610|0|0|0|
|street, far|gtcrn|-45.1|-69.6||||||0|0|
|street, loud|raw|-33.1|-33.1||||||1|0|
|street, loud|session|-33.1|-65.8|0.223|0.476|0.717|3590|170|0|0|
|street, loud|v0.2|-33.1|-65.9|0.223|0.476|0.716|3590|170|0|0|
|street, loud|v0.2-floor12|-33.1|-45.3|0.223|0.476|0.716|3590|170|1|0|
|street, loud|v0.2-48k|-33.1|-67.2|0.202|0.479|0.681|3890|50|0||
|street, loud|v0.2-little|-33.1|-63.4|0.295|0.623|0.792|7830|90|0||
|street, loud|v0.1-48k|-33.1|-65.2|0.065|0.191|0.564|1230|80|0||
|street, loud|v0.1|-33.1|-68.3|0.087|0.253|0.634|1390|40|0|0|
|street, loud|gtcrn|-33.1|-62.3||||||0|0|
|keyboard, far|raw|-56.3|-56.3||||||0|0|
|keyboard, far|session|-56.3|-74.2|0.007|0.025|0.09|20|0|0|0|
|keyboard, far|v0.2|-56.3|-74.2|0.007|0.025|0.09|20|0|0|0|
|keyboard, far|v0.2-floor12|-56.3|-68.0|0.007|0.025|0.09|20|0|0|0|
|keyboard, far|v0.2-48k|-56.3|-77.4|0.009|0.03|0.123|20|0|0||
|keyboard, far|v0.2-little|-56.3|-82.4|0.002|0.004|0.02|10|0|0||
|keyboard, far|v0.1-48k|-56.3|-59.4|0.002|0.006|0.022|0|0|0||
|keyboard, far|v0.1|-56.3|-59.8|0.003|0.011|0.045|10|0|0|0|
|keyboard, far|gtcrn|-56.3|-73.8||||||0|0|
|keyboard, loud|raw|-44.6|-44.6||||||1|0|
|keyboard, loud|session|-44.6|-73.6|0.004|0.013|0.062|20|10|0|0|
|keyboard, loud|v0.2|-44.6|-73.3|0.004|0.013|0.062|20|10|0|0|
|keyboard, loud|v0.2-floor12|-44.6|-57.0|0.004|0.013|0.062|20|10|0|0|
|keyboard, loud|v0.2-48k|-44.6|-80.9|0.003|0.012|0.06|20|0|0||
|keyboard, loud|v0.2-little|-44.6|-75.8|0.002|0.005|0.032|10|0|0||
|keyboard, loud|v0.1-48k|-44.6|-48.4|0.001|0.003|0.024|10|0|0||
|keyboard, loud|v0.1|-44.6|-49.6|0.002|0.006|0.032|10|0|0|0|
|keyboard, loud|gtcrn|-44.6|-58.1||||||0|0|

### Input 8k-ulaw

|bed|chain|before|after|p10|p50|p90|longest >= 0.5 (ms)|longest >= 0.9 (ms)|energy turns|Silero turns|
|---|---|---|---|---|---|---|---|---|---|---|
|quiet room|raw|-67.8|-67.8||||||0||
|quiet room|session|-67.8|-98.3|0.087|0.306|0.539|1020|0|0||
|quiet room|v0.2|-67.8|-98.7|0.088|0.302|0.54|1020|0|0||
|quiet room|v0.1|-67.8|-73.4|0.002|0.003|0.01|0|0|0||
|tv, far|raw|-50.9|-50.9||||||7||
|tv, far|session|-50.9|-58.7|0.018|0.621|0.981|2740|1510|0||
|tv, far|v0.2|-50.9|-58.7|0.018|0.627|0.981|2740|1510|0||
|tv, far|v0.1|-50.9|-52.5|0.043|0.892|0.996|1060|890|2||
|tv, loud|raw|-39.1|-39.1||||||7||
|tv, loud|session|-39.1|-47.0|0.011|0.701|0.986|2770|2520|8||
|tv, loud|v0.2|-39.1|-47.0|0.011|0.699|0.986|2770|2520|8||
|tv, loud|v0.1|-39.1|-40.2|0.01|0.859|0.996|960|880|8||
|talkers, far|raw|-50.2|-50.2||||||4||
|talkers, far|session|-50.2|-54.5|0.17|0.955|0.999|4560|1590|1||
|talkers, far|v0.2|-50.2|-54.5|0.17|0.954|0.999|4560|1590|1||
|talkers, far|v0.1|-50.2|-51.4|0.298|0.96|0.997|3230|1310|3||
|talkers, loud|raw|-38.3|-38.3||||||3||
|talkers, loud|session|-38.3|-43.8|0.238|0.923|0.997|4620|1570|6||
|talkers, loud|v0.2|-38.3|-43.8|0.237|0.923|0.997|4620|1570|6||
|talkers, loud|v0.1|-38.3|-39.5|0.173|0.948|0.997|1350|740|3||
|street, far|raw|-45.0|-45.0||||||1||
|street, far|session|-45.0|-76.2|0.03|0.338|0.639|3110|70|0||
|street, far|v0.2|-45.0|-76.2|0.03|0.337|0.639|3110|70|0||
|street, far|v0.1|-45.0|-68.0|0.086|0.2|0.515|370|0|0||
|street, loud|raw|-33.1|-33.1||||||1||
|street, loud|session|-33.1|-66.9|0.234|0.495|0.707|3760|30|0||
|street, loud|v0.2|-33.1|-66.9|0.236|0.495|0.708|3760|30|0||
|street, loud|v0.1|-33.1|-67.9|0.089|0.26|0.635|1450|60|0||
|keyboard, far|raw|-56.3|-56.3||||||0||
|keyboard, far|session|-56.3|-74.9|0.007|0.023|0.094|20|10|0||
|keyboard, far|v0.2|-56.3|-74.8|0.007|0.023|0.094|20|10|0||
|keyboard, far|v0.1|-56.3|-59.8|0.003|0.01|0.035|10|0|0||
|keyboard, loud|raw|-44.6|-44.6||||||1||
|keyboard, loud|session|-44.6|-76.4|0.004|0.013|0.064|10|10|0||
|keyboard, loud|v0.2|-44.6|-76.5|0.004|0.013|0.063|10|10|0||
|keyboard, loud|v0.1|-44.6|-50.3|0.002|0.006|0.034|20|0|0||

### Input 16k

|bed|chain|before|after|p10|p50|p90|longest >= 0.5 (ms)|longest >= 0.9 (ms)|energy turns|Silero turns|
|---|---|---|---|---|---|---|---|---|---|---|
|quiet room|raw|-65.0|-65.0||||||0||
|quiet room|session|-65.0|-93.6|0.274|0.495|0.681|1600|30|0||
|quiet room|v0.2|-65.0|-93.2|0.325|0.498|0.714|2350|30|0||
|quiet room|v0.2-48k|-65.0|-92.0|0.276|0.526|0.712|2080|50|0||
|quiet room|v0.1-48k|-65.0|-97.8|0.002|0.004|0.017|560|0|0||
|quiet room|v0.1|-65.0|-94.8|0.003|0.005|0.018|0|0|0||
|tv, far|raw|-50.8|-50.8||||||7||
|tv, far|session|-50.8|-61.3|0.005|0.178|0.961|2070|820|0||
|tv, far|v0.2|-50.8|-61.2|0.005|0.181|0.961|2070|820|0||
|tv, far|v0.2-48k|-50.8|-60.1|0.006|0.326|0.972|1960|860|0||
|tv, far|v0.1-48k|-50.8|-51.6|0.013|0.694|0.993|1000|640|5||
|tv, far|v0.1|-50.8|-51.5|0.017|0.669|0.992|1110|830|5||
|tv, loud|raw|-39.0|-39.0||||||6||
|tv, loud|session|-39.0|-50.5|0.004|0.278|0.945|2800|1170|6||
|tv, loud|v0.2|-39.0|-50.6|0.004|0.275|0.946|2800|1170|6||
|tv, loud|v0.2-48k|-39.0|-50.8|0.004|0.243|0.888|2420|870|5||
|tv, loud|v0.1-48k|-39.0|-39.2|0.003|0.761|0.996|1030|830|7||
|tv, loud|v0.1|-39.0|-39.2|0.004|0.767|0.995|1060|830|7||
|talkers, far|raw|-50.1|-50.1||||||4||
|talkers, far|session|-50.1|-55.6|0.05|0.875|0.996|4100|1420|1||
|talkers, far|v0.2|-50.1|-55.7|0.053|0.864|0.996|3210|1420|1||
|talkers, far|v0.2-48k|-50.1|-56.1|0.058|0.873|0.996|3150|1450|1||
|talkers, far|v0.1-48k|-50.1|-50.8|0.105|0.915|0.996|930|730|4||
|talkers, far|v0.1|-50.1|-50.8|0.135|0.918|0.996|1340|740|4||
|talkers, loud|raw|-38.2|-38.2||||||3||
|talkers, loud|session|-38.2|-44.8|0.14|0.86|0.994|4630|1440|5||
|talkers, loud|v0.2|-38.2|-44.8|0.143|0.861|0.994|4640|1440|5||
|talkers, loud|v0.2-48k|-38.2|-45.2|0.12|0.859|0.994|5020|1530|7||
|talkers, loud|v0.1-48k|-38.2|-38.6|0.074|0.941|0.998|1340|730|3||
|talkers, loud|v0.1|-38.2|-38.6|0.089|0.941|0.997|1320|730|3||
|street, far|raw|-44.8|-44.8||||||1||
|street, far|session|-44.8|-75.6|0.014|0.266|0.577|1990|20|0||
|street, far|v0.2|-44.8|-75.6|0.014|0.268|0.574|1990|20|0||
|street, far|v0.2-48k|-44.8|-73.5|0.014|0.229|0.623|2400|370|0||
|street, far|v0.1-48k|-44.8|-60.6|0.007|0.014|0.04|0|0|0||
|street, far|v0.1|-44.8|-65.7|0.017|0.041|0.12|10|0|0||
|street, loud|raw|-32.8|-32.8||||||1||
|street, loud|session|-32.8|-63.8|0.163|0.505|0.822|6200|370|0||
|street, loud|v0.2|-32.8|-63.7|0.163|0.504|0.822|6200|370|0||
|street, loud|v0.2-48k|-32.8|-63.6|0.187|0.478|0.79|6290|680|0||
|street, loud|v0.1-48k|-32.8|-63.8|0.008|0.016|0.044|0|0|0||
|street, loud|v0.1|-32.8|-61.4|0.02|0.049|0.13|0|0|0||
|keyboard, far|raw|-55.5|-55.5||||||0||
|keyboard, far|session|-55.5|-88.1|0.003|0.007|0.025|10|0|0||
|keyboard, far|v0.2|-55.5|-88.0|0.003|0.007|0.026|10|0|0||
|keyboard, far|v0.2-48k|-55.5|-85.1|0.003|0.009|0.036|10|0|0||
|keyboard, far|v0.1-48k|-55.5|-61.6|0.001|0.005|0.018|20|0|0||
|keyboard, far|v0.1|-55.5|-59.4|0.005|0.028|0.744|940|410|0||
|keyboard, loud|raw|-44.0|-44.0||||||1||
|keyboard, loud|session|-44.0|-91.2|0.002|0.004|0.022|10|0|0||
|keyboard, loud|v0.2|-44.0|-91.2|0.002|0.004|0.022|10|0|0||
|keyboard, loud|v0.2-48k|-44.0|-93.5|0.002|0.005|0.026|10|0|0||
|keyboard, loud|v0.1-48k|-44.0|-53.0|0.0|0.002|0.01|0|0|0||
|keyboard, loud|v0.1|-44.0|-51.7|0.001|0.003|0.017|10|0|0||

## Replies over beds, 8 kHz A-law

Fourteen replies per line. Clipped: at least 40 ms of the first 200 ms of the
reply attenuated by more than 10 dB. Lost: share of all active reply frames
attenuated by more than 10 dB. Gate: replies whose probability stays at or over
0.9 for 100 ms.

|bed|reply|chain|clipped|first 200 ms: lost ms|lost|gate|recognised|energy VAD on|Silero on|
|---|---|---|---|---|---|---|---|---|---|
|quiet room|normal|raw|0|0|0%||13|14|14|
|quiet room|normal|session|2|13|2%|14|12|14|14|
|quiet room|normal|v0.2|2|13|2%|14|13|14|14|
|quiet room|normal|v0.2-floor12|2|13|2%|14|13|14|14|
|quiet room|normal|v0.2-48k|1|7|1%|14||14||
|quiet room|normal|v0.2-little|3|15|3%|14||14||
|quiet room|normal|v0.1-48k|0|0|0%|14||14||
|quiet room|normal|v0.1|0|0|0%|14|14|14|14|
|quiet room|normal|gtcrn|4|21|5%||12|14|14|
|quiet room|low|raw|0|0|0%||13|14|14|
|quiet room|low|session|0|6|1%|14|13|14|14|
|quiet room|low|v0.2|0|6|1%|14|14|14|14|
|quiet room|low|v0.2-floor12|0|5|1%|14|13|14|14|
|quiet room|low|v0.2-48k|2|15|2%|14||14||
|quiet room|low|v0.2-little|3|17|3%|14||14||
|quiet room|low|v0.1-48k|0|0|0%|14||14||
|quiet room|low|v0.1|0|0|0%|14|14|14|14|
|quiet room|low|gtcrn|5|27|7%||11|14|14|
|tv, far|normal|raw|0|0|0%||12|14|14|
|tv, far|normal|session|6|60|7%|14|9|14|14|
|tv, far|normal|v0.2|6|61|7%|14|9|14|14|
|tv, far|normal|v0.2-floor12|5|59|7%|14|13|14|14|
|tv, far|normal|v0.2-48k|6|61|9%|14||14||
|tv, far|normal|v0.2-little|6|54|7%|14||14||
|tv, far|normal|v0.1-48k|1|9|2%|14||14||
|tv, far|normal|v0.1|1|9|2%|14|12|14|14|
|tv, far|normal|gtcrn|8|65|14%||10|14|14|
|tv, far|low|raw|0|1|0%||9|14|9|
|tv, far|low|session|11|116|25%|13|4|11|8|
|tv, far|low|v0.2|11|116|25%|13|4|10|10|
|tv, far|low|v0.2-floor12|9|102|22%|13|8|10|9|
|tv, far|low|v0.2-48k|11|111|23%|13||12||
|tv, far|low|v0.2-little|11|98|16%|14||14||
|tv, far|low|v0.1-48k|1|11|2%|14||14||
|tv, far|low|v0.1|1|9|2%|14|9|14|12|
|tv, far|low|gtcrn|4|24|9%||8|14|13|
|tv, loud|normal|raw|0|0|0%||13|14|14|
|tv, loud|normal|session|9|102|21%|14|7|14|13|
|tv, loud|normal|v0.2|9|103|21%|14|7|14|13|
|tv, loud|normal|v0.2-floor12|9|94|19%|14|10|14|14|
|tv, loud|normal|v0.2-48k|10|107|23%|14||14||
|tv, loud|normal|v0.2-little|10|86|16%|14||14||
|tv, loud|normal|v0.1-48k|2|6|2%|14||14||
|tv, loud|normal|v0.1|2|6|2%|14|11|14|14|
|tv, loud|normal|gtcrn|10|61|14%||8|14|14|
|tv, loud|low|raw|0|2|1%||4|14|8|
|tv, loud|low|session|11|114|47%|12|1|12|9|
|tv, loud|low|v0.2|11|114|47%|12|2|12|9|
|tv, loud|low|v0.2-floor12|11|94|40%|12|4|14|8|
|tv, loud|low|v0.2-48k|13|121|46%|13||12||
|tv, loud|low|v0.2-little|12|111|48%|12||11||
|tv, loud|low|v0.1-48k|1|10|8%|14||14||
|tv, loud|low|v0.1|1|6|7%|14|4|14|14|
|tv, loud|low|gtcrn|1|9|8%||4|14|14|
|talkers, far|normal|raw|0|0|0%||12|14|14|
|talkers, far|normal|session|12|138|25%|14|7|14|12|
|talkers, far|normal|v0.2|12|138|25%|14|7|14|12|
|talkers, far|normal|v0.2-floor12|12|136|24%|14|14|14|13|
|talkers, far|normal|v0.2-48k|9|101|19%|14||14||
|talkers, far|normal|v0.2-little|8|77|11%|14||14||
|talkers, far|normal|v0.1-48k|2|11|2%|14||14||
|talkers, far|normal|v0.1|2|11|2%|14|12|14|14|
|talkers, far|normal|gtcrn|10|61|12%||9|14|14|
|talkers, far|low|raw|0|2|1%||10|14|8|
|talkers, far|low|session|11|87|23%|14|6|12|10|
|talkers, far|low|v0.2|11|87|23%|14|6|12|11|
|talkers, far|low|v0.2-floor12|10|82|21%|14|8|12|7|
|talkers, far|low|v0.2-48k|9|82|26%|14||12||
|talkers, far|low|v0.2-little|8|86|25%|13||12||
|talkers, far|low|v0.1-48k|3|16|5%|14||14||
|talkers, far|low|v0.1|2|16|5%|14|9|14|9|
|talkers, far|low|gtcrn|5|32|13%||9|14|10|
|talkers, loud|normal|raw|0|0|0%||12|14|14|
|talkers, loud|normal|session|11|134|43%|14|3|14|10|
|talkers, loud|normal|v0.2|11|133|43%|14|3|14|10|
|talkers, loud|normal|v0.2-floor12|10|131|40%|14|11|14|10|
|talkers, loud|normal|v0.2-48k|12|139|42%|14||14||
|talkers, loud|normal|v0.2-little|10|104|34%|13||14||
|talkers, loud|normal|v0.1-48k|1|11|2%|14||14||
|talkers, loud|normal|v0.1|2|12|3%|14|11|14|14|
|talkers, loud|normal|gtcrn|6|31|10%||8|14|14|
|talkers, loud|low|raw|0|6|3%||3|14|0|
|talkers, loud|low|session|10|84|40%|13|1|12|6|
|talkers, loud|low|v0.2|10|84|40%|13|1|12|6|
|talkers, loud|low|v0.2-floor12|10|70|33%|13|2|13|4|
|talkers, loud|low|v0.2-48k|10|69|36%|14||13||
|talkers, loud|low|v0.2-little|9|96|49%|12||13||
|talkers, loud|low|v0.1-48k|1|12|12%|14||14||
|talkers, loud|low|v0.1|2|14|13%|14|1|14|11|
|talkers, loud|low|gtcrn|3|27|13%||1|14|11|
|street, far|normal|raw|0|0|0%||13|14|14|
|street, far|normal|session|1|10|2%|14|13|14|14|
|street, far|normal|v0.2|1|10|2%|14|13|14|14|
|street, far|normal|v0.2-floor12|1|9|2%|14|14|14|14|
|street, far|normal|v0.2-48k|2|16|3%|14||14||
|street, far|normal|v0.2-little|2|10|2%|14||14||
|street, far|normal|v0.1-48k|2|13|3%|14||14||
|street, far|normal|v0.1|2|12|2%|14|11|14|14|
|street, far|normal|gtcrn|6|28|7%||13|14|14|
|street, far|low|raw|0|1|2%||6|14|1|
|street, far|low|session|8|44|30%|14|4|14|10|
|street, far|low|v0.2|8|44|30%|14|5|14|10|
|street, far|low|v0.2-floor12|6|35|26%|14|5|14|6|
|street, far|low|v0.2-48k|8|44|31%|14||14||
|street, far|low|v0.2-little|7|51|31%|14||13||
|street, far|low|v0.1-48k|8|49|31%|11||14||
|street, far|low|v0.1|8|54|32%|11|5|13|7|
|street, far|low|gtcrn|9|68|42%||4|11|5|
|street, loud|normal|raw|0|0|0%||10|14|11|
|street, loud|normal|session|3|27|11%|14|9|14|14|
|street, loud|normal|v0.2|3|27|11%|14|8|14|14|
|street, loud|normal|v0.2-floor12|3|24|9%|14|9|14|14|
|street, loud|normal|v0.2-48k|3|26|10%|14||14||
|street, loud|normal|v0.2-little|3|26|9%|14||14||
|street, loud|normal|v0.1-48k|5|33|13%|14||14||
|street, loud|normal|v0.1|5|32|13%|14|9|14|14|
|street, loud|normal|gtcrn|6|37|16%||8|14|14|
|street, loud|low|raw|0|4|6%||1|14|0|
|street, loud|low|session|13|116|69%|12|1|9|4|
|street, loud|low|v0.2|13|116|69%|12|1|9|5|
|street, loud|low|v0.2-floor12|11|100|58%|12|1|14|0|
|street, loud|low|v0.2-48k|14|128|71%|11||9||
|street, loud|low|v0.2-little|13|120|70%|12||11||
|street, loud|low|v0.1-48k|14|149|87%|2||4||
|street, loud|low|v0.1|13|147|88%|3|1|5|3|
|street, loud|low|gtcrn|14|144|86%||0|4|1|
|keyboard, far|normal|raw|0|0|0%||12|14|14|
|keyboard, far|normal|session|1|12|2%|14|12|14|14|
|keyboard, far|normal|v0.2|1|12|2%|14|12|14|14|
|keyboard, far|normal|v0.2-floor12|1|11|2%|14|13|14|14|
|keyboard, far|normal|v0.2-48k|1|14|2%|14||14||
|keyboard, far|normal|v0.2-little|2|16|3%|14||14||
|keyboard, far|normal|v0.1-48k|1|8|1%|14||14||
|keyboard, far|normal|v0.1|0|0|0%|14|12|14|14|
|keyboard, far|normal|gtcrn|6|30|7%||11|14|14|
|keyboard, far|low|raw|0|0|0%||14|14|13|
|keyboard, far|low|session|1|11|2%|14|12|14|13|
|keyboard, far|low|v0.2|1|11|3%|14|12|14|12|
|keyboard, far|low|v0.2-floor12|1|10|2%|14|13|14|14|
|keyboard, far|low|v0.2-48k|2|15|4%|14||14||
|keyboard, far|low|v0.2-little|1|9|2%|14||14||
|keyboard, far|low|v0.1-48k|1|4|1%|14||14||
|keyboard, far|low|v0.1|1|4|1%|14|13|14|13|
|keyboard, far|low|gtcrn|5|31|10%||10|14|14|
|keyboard, loud|normal|raw|0|0|0%||13|14|14|
|keyboard, loud|normal|session|0|5|1%|14|13|14|14|
|keyboard, loud|normal|v0.2|0|5|1%|14|13|14|14|
|keyboard, loud|normal|v0.2-floor12|0|5|1%|14|13|14|14|
|keyboard, loud|normal|v0.2-48k|1|13|2%|14||14||
|keyboard, loud|normal|v0.2-little|2|17|4%|14||14||
|keyboard, loud|normal|v0.1-48k|1|9|2%|14||14||
|keyboard, loud|normal|v0.1|1|9|2%|14|12|14|14|
|keyboard, loud|normal|gtcrn|6|32|8%||11|14|14|
|keyboard, loud|low|raw|0|0|0%||13|14|6|
|keyboard, loud|low|session|1|9|5%|14|10|14|13|
|keyboard, loud|low|v0.2|1|9|5%|14|10|14|13|
|keyboard, loud|low|v0.2-floor12|1|5|4%|14|13|14|14|
|keyboard, loud|low|v0.2-48k|2|19|8%|14||14||
|keyboard, loud|low|v0.2-little|2|18|7%|14||14||
|keyboard, loud|low|v0.1-48k|1|6|5%|14||14||
|keyboard, loud|low|v0.1|0|2|4%|14|13|14|8|
|keyboard, loud|low|gtcrn|6|33|19%||9|14|13|

## Lead-ins, 8 kHz A-law

The 2 s of bed before each reply, without the first second for the gate: in how many
a turn starts too early, by each stand-in server VAD, and by a gate that opens after
100 ms at or over a probability of 0.9. Then the replies that open this gate, and how
long after their first active frame: median, 95th percentile, maximum in ms.

|bed|chain|samples|energy|Silero|gate|gate on reply|opens after|
|---|---|---|---|---|---|---|---|
|quiet room|raw|28|0|0||||
|quiet room|session|28|0|0|0|28|110, 150, 210|
|quiet room|v0.2|28|0|0|0|28|110, 150, 210|
|quiet room|v0.2-floor12|28|0|0|0|28|110, 150, 210|
|quiet room|v0.2-48k|28|0||0|28|120, 200, 210|
|quiet room|v0.2-little|28|0||0|28|100, 220, 220|
|quiet room|v0.1-48k|28|0||0|28|110, 230, 230|
|quiet room|v0.1|28|0|0|0|28|120, 230, 230|
|quiet room|gtcrn|28|0|0||||
|tv and talkers|raw|112|71|18||||
|tv and talkers|session|112|48|49|74|108|120, 500, 2140|
|tv and talkers|v0.2|112|49|49|75|108|120, 500, 2140|
|tv and talkers|v0.2-floor12|112|55|28|75|108|120, 500, 2140|
|tv and talkers|v0.2-48k|112|44||65|110|140, 500, 1030|
|tv and talkers|v0.2-little|112|40||63|106|150, 560, 980|
|tv and talkers|v0.1-48k|112|69||106|112|100, 170, 510|
|tv and talkers|v0.1|112|70|69|109|112|100, 160, 320|
|tv and talkers|gtcrn|112|58|72||||
|street and keyboard|raw|112|42|1||||
|street and keyboard|session|112|0|1|0|110|120, 240, 1860|
|street and keyboard|v0.2|112|0|0|0|110|120, 240, 1860|
|street and keyboard|v0.2-floor12|112|9|0|0|110|120, 240, 1860|
|street and keyboard|v0.2-48k|112|0||0|109|120, 230, 660|
|street and keyboard|v0.2-little|112|1||1|110|120, 260, 2220|
|street and keyboard|v0.1-48k|112|2||0|97|130, 380, 2270|
|street and keyboard|v0.1|112|4|0|5|98|130, 370, 2280|
|street and keyboard|gtcrn|112|0|0||||

## Clipped first syllables by reply

Speech beds are tv and talkers, noise beds are street and keyboard; both levels
of bed and reply together.

|reply|chain|quiet room|speech beds|noise beds|
|---|---|---|---|---|
|好的|raw|0/8|0/32|0/32|
|好的|session|2/8|23/32|13/32|
|好的|v0.2|2/8|23/32|13/32|
|好的|v0.2-floor12|2/8|23/32|13/32|
|好的|v0.2-48k|3/8|24/32|17/32|
|好的|v0.2-little|6/8|26/32|18/32|
|好的|v0.1-48k|0/8|12/32|17/32|
|好的|v0.1|0/8|12/32|15/32|
|好的|gtcrn|6/8|19/32|26/32|
|不需要|raw|0/8|0/32|0/32|
|不需要|session|0/8|18/32|6/32|
|不需要|v0.2|0/8|18/32|6/32|
|不需要|v0.2-floor12|0/8|17/32|4/32|
|不需要|v0.2-48k|0/8|16/32|7/32|
|不需要|v0.2-little|0/8|18/32|5/32|
|不需要|v0.1-48k|0/8|0/32|6/32|
|不需要|v0.1|0/8|0/32|6/32|
|不需要|gtcrn|3/8|17/32|19/32|
|sentence (synthetic)|raw|0/8|0/32|0/32|
|sentence (synthetic)|session|0/8|26/32|6/32|
|sentence (synthetic)|v0.2|0/8|26/32|6/32|
|sentence (synthetic)|v0.2-floor12|0/8|23/32|4/32|
|sentence (synthetic)|v0.2-48k|0/8|25/32|6/32|
|sentence (synthetic)|v0.2-little|0/8|19/32|6/32|
|sentence (synthetic)|v0.1-48k|0/8|0/32|6/32|
|sentence (synthetic)|v0.1|0/8|1/32|6/32|
|sentence (synthetic)|gtcrn|0/8|9/32|10/32|
|sentence (human)|raw|0/4|0/16|0/16|
|sentence (human)|session|0/4|14/16|3/16|
|sentence (human)|v0.2|0/4|14/16|3/16|
|sentence (human)|v0.2-floor12|0/4|13/16|3/16|
|sentence (human)|v0.2-48k|0/4|15/16|3/16|
|sentence (human)|v0.2-little|0/4|11/16|3/16|
|sentence (human)|v0.1-48k|0/4|0/16|4/16|
|sentence (human)|v0.1|0/4|0/16|3/16|
|sentence (human)|gtcrn|0/4|2/16|3/16|

