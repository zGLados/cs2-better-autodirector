# Replay: measure the auto director on demos

Runs the app's camera logic (package `gui/director`) on CS2 demos. It simulates GSI (an update every 0.1 s, the director loop every 0.5 s and 0.25 s delay per switch) and measures how many kills the camera caught.

By default the replay measures the **kill-prediction model** (app flag `-predict`); use `-legacy` for the app's default encounter logic.

## Usage

Needs Go 1.24+ (from this folder):

```powershell
cd tools\replay
go run . "C:\...\csgo\match-1.dem" "C:\...\csgo\match-2.dem"
```

Output per demo and in total:

- **camera on killer at the kill** – the camera was on the killer when the kill happened
- **1s / 2s / 3s before** – the camera was already on the killer before (measures prediction)
- **kill on screen** – killer or victim on camera
- **switches per live minute** – camera switches per minute of live round

`missed_kills.csv` lists every missed kill with its `tick` (use `demo_gototick <tick>` in CS2 to watch it).

Rounds with more than 3 minutes "live" are treated as broken demo data and ignored.

## Options

| Option | What it does |
|---|---|
| `-legacy` | use the encounter logic (app default) instead of the prediction model, to compare |
| `-pred "margin=0.05,dwell=3"` | change the switching rules of the prediction mode |
| `-modeldir folder` | use `folder\<demo>.json` as the model (test with a model that has not seen the demo) |
| `-dataset data.csv` | write the training data for the model |
| `-aimcheck` | check that the aim direction is read correctly |
| `-v` | print the director's decisions |

## Retrain the model with new demos

```powershell
go run . -dataset data.csv <demos...>
python train.py data.csv models          # needs pandas and scikit-learn
go run . -modeldir models <demos...>     # measure with models that have not seen each demo
copy models\model.go ..\..\gui\director\model.go   # update the app's built-in model
```
