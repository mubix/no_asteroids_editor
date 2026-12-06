# Save format and ID reference

This reference covers Steam wrapper version **1**, save version **1**, revision **7**, with game mappings for **No Asteroids 1.0.15**, build `1.0.15-df47111e8`. It is not an official specification. Updates can add fields without changing `rev`, and mods may use different values.

Descriptions marked **inferred** are tentative interpretations of saved IDs, not guaranteed in-game labels. Unknown fields and fields outside the supported controls are preserved.

Further references: [No Asteroids on Steam](https://store.steampowered.com/app/5527800/No_Asteroids/), [official game updates](https://steamcommunity.com/app/5527800/allnews/), the [community save editor](https://github.com/asd9176506911298/No-Asteroids-Save-Editor/blob/main/index.html), and [WikiTactics' mineral reference](https://noasteroids.wikitactics.com/asteroids-and-ores/). Limits and available content can differ between game versions.

## Files and wrapper

The first slot uses `save.json` and `world.b64`. Slots 2–5 append the same suffix to both names. These are Steam cloud copies. Local LevelDB/IndexedDB storage under the game's AppData directory is a separate representation and is not handled by this editor.

| Wrapper key | Type | Meaning / handling |
|---|---|---|
| `v` | number | Wrapper version; `1` supported |
| `writer` | number | Writer marker; meaning beyond that unverified; preserved |
| `at` | number | Save timestamp in Unix milliseconds; advanced when writing |
| `account` | string | Account identifier; preserved without converting to a JavaScript number |
| `world` | number | Paired world timestamp; 0 means no world. Must be a nonnegative safe integer. |
| `save` | object | Campaign data described below |
| `ach` | string array | Achievement identifiers; preserved, not synchronized to Steam by the editor |
| `progress` | object | Cross-achievement progress collections; keys include `tapes`, `events`, `charges`, `scope` |

Writes use `max(current time + 600000, previous at + 1)` for `at`. Restores compare the current and backed-up timestamps first. The ten-minute lead helps the game recognize an external edit as newer than its local copy. It is not a guarantee against Steam Cloud or local database replacement. `world` and the world's own stamp are never advanced for ordinary edits. The game also checks the world seed against `save.post.rock.seed`, falling back to `save.seed`; the editor checks that pairing when a seed is present. Wrappers containing `inlineAt` or `inlineWorld` are blocked from ordinary edits: they use an inline cloud-transfer format with separate timestamp rules. Let the game and Steam finish syncing, close the game, then reload.

The editor preserves numeric precision while modifying only selected paths. Large identifiers and fractional values in untouched fields retain their numeric representation. Whitespace and object key order may change; semantic data outside the selected fields and documented tool, mount-control, and timestamp adjustments is retained. Duplicate object keys are rejected rather than interpreted ambiguously.

## Editable limits

Bounded fields use integer sliders from **0** through the following maximum; fields capped at **1** use switches but remain JSON numbers. The Go write API checks the same bounds, including direct API requests. These limits apply to game build 1.0.15-df47111e8. They are not an official compatibility guarantee for every build or mod.

| Saved upgrade path | Maximum |
|---|---:|
| `skills.air`, `skills.jet` | 12 |
| `skills.cargo` | 17 |
| `skills.compact`, `skills.scan` | 6 |
| `skills.legs`, `skills.buyers` | 10 |
| `skills.yield`, `skills.luck` | 20 |
| `skills.tether` | 4 |
| `skills.lamp` | 3 |
| `skills.phones`, `skills.nav`, `skills.hop` | 1 |
| `toolUps.power`, `toolUps.rate`, `toolUps.radius` | 20 |
| `chargeUps.blast` | 10 |
| `chargeUps.stock` | 6 |
| `chargeUps.boost.charge`, `.heavy`, `.shaped`, `.quake`, `.singularity` | 3 |
| `panels` | 5 |
| `chargeUps.free` | 2 |
| `gunUps.caliber`, `gunUps.power`, `gunUps.rate`, `gunUps.hold` | 10 |
| `droneUps.digger.power`, `droneUps.digger.rate` | 8 |
| `droneUps.digger.swarm`, `droneUps.miner.swarm`, `droneUps.sapper.swarm` | 3 |
| `droneUps.miner.power` | 8 |
| `droneUps.miner.range` | 6 |
| `droneUps.oxygen.tank`, `droneUps.oxygen.reload` | 4 |
| `droneUps.sapper.blast` | 8 |
| `droneUps.sapper.reload` | 6 |

Related references: [Wikily skills and tools](https://wikily.gg/no-asteroids/upgrades), [charge upgrades](https://wikily.gg/no-asteroids/charges), [drone upgrades](https://wikily.gg/no-asteroids/drones/upgrades), [ship upgrades](https://wikily.gg/no-asteroids/ship-guns/upgrades), and [WikiTactics' upgrade catalog](https://noasteroids.wikitactics.com/upgrades/).

Carried-count sliders use these base capacities at the selected Stock level `S`: `charges` = `12 + 4S`; `gear.shaped` and `gear.booster` = `6 + S`; `gear.heavy` and `gear.quake` = `4 + S`; `gear.singularity` = `3 + S`. For shared gear (`ownBuilds` false), multiply by `1 + 0.5 × (crew - 1)`, then round to the nearest integer, with halves rounded up. `crew` is the peak simultaneous human-miner count in the **last completed shift**, excluding bots; `crewMax` is not used. Separate gear (`ownBuilds` true) uses multiplier 1. Rigs and beacons each cap at 3 without either multiplier. For example, Stock 2 and two miners allow 30 basic charges and 8 singularities.

Missing crew defaults to 1. An invalid crew count outside whole numbers 1–8 or an unrecognized sharing setting uses solo capacity for new edits. Missing or invalid Stock uses level 0. Existing quantities are preserved. The editor does not edit `crew`, `crewMax`, `ownBuilds`, or `crewBuilds`. With separate gear enabled, the editable build belongs to the host; other players’ builds remain unchanged.

When Stock and a count are edited together, validation uses the proposed Stock value regardless of request order. Lowering Stock does not automatically change an untouched count. A pending count edit that exceeds the new capacity must be corrected or discarded before saving.

Existing values outside these ranges never expand the limits. They are displayed with an explicit **Set to …** action and are preserved on unrelated edits. This also covers fractional or negative saved levels. Unused drone properties are preserved without controls. Credits, bank quantities, and stored-module counts keep numeric inputs and broad editor safeguards; those safeguards are not claimed as game maxima. Auto-refill is a three-choice control: 0 = not purchased, 1 = enabled, 2 = purchased but off. It is not a numeric 0/1 switch. Verify changed campaigns in the game and keep backups.

## Materials and indexed arrays

`bank[index]` stores material quantities. The material array has 116 entries in this game build, including unused and mod slots. An array's size is **not** evidence that every index is a usable item. `glut` and `oreSince` have the same array length; their roles are inferred as market saturation and recent ore counters. `museum.minerals` and `mined` contain lists of material IDs, rather than quantities.

| Numeric ID | Meaning | Editor behavior |
|---:|---|---|
| 0 | Void | Not inventory; preserved |
| 1 | Regolith | Ordinary rock |
| 2 | Stone | Ordinary rock |
| 3 | Deep stone | Ordinary rock |
| 4 | Core metal | Ordinary rock |
| 5 | Space ice | Editable bank quantity |
| 6 | Meteoric iron | Editable bank quantity |
| 7 | Star gold | Editable bank quantity |
| 8 | Space crystal | Editable bank quantity |
| 9 | Plasmite | Editable bank quantity |
| 10 | Neutronium | Editable bank quantity |
| 11 | Dark matter | Editable bank quantity |
| 12 | Antimatter | Editable bank quantity |
| 13 | Basalt | Ordinary rock |
| 14 | Nickel | Editable bank quantity |
| 15 | Titanium | Editable bank quantity |
| 16 | Strange matter | Editable bank quantity |
| 17 | Breccia | Ordinary rock |
| 18 | Peridotite | Ordinary rock |
| 19 | Obsidian | Ordinary rock |
| 20 | Bismuth | Editable bank quantity |
| 21 | Uranium | Editable bank quantity |
| 22 | Diamond | Editable bank quantity |
| 23–99 | Unassigned material slots in this build | Preserved |
| 100–115 | Mod material slots | Preserved; names depend on the mod |

Fractional quantities are supported. The eight ordinary rock materials feed the separate pooled `save.rock` balance, exposed as **Stored rock**. They are not separate bank controls. Editing stored rock or mineral quantities does not alter mined history, the museum, market glut, sale earnings, or achievements.

## Tools and upgrades

The following names agree with the current build’s English labels. IDs are strings, not numeric item indices.

| Tool ID | Name |
|---|---|
| `pickaxe` | Pickaxe |
| `hammer` | Sledgehammer |
| `drill` | Drill |
| `laser` | Laser |
| `plasma` | Plasma cutter |
| `swarm` | Missile swarm |
| `lance` | Lance |
| `slicer` | Slicer |

`tools` is the ownership list; `tool` is the active ID. `toolsHad` records ownership history. `toolsAway` and `toolDebuts` are auxiliary tool state (inferred). The editor keeps unknown/mod tool IDs, requires a pickaxe, adds newly owned tools to existing history, and changes the active tool to pickaxe if the chosen edit removes it. Explicitly selecting an unowned or away tool is rejected. Removing ownership does not erase its history. Other progression hooks remain unchanged.

`toolUps.power` = Hit power, `toolUps.rate` = Tempo, and `toolUps.radius` = Sweep. These are shared upgrade levels. `upSteps` is an observed numeric companion field whose exact role is unverified; it is preserved.

### Suit skill IDs

Each lives under `save.skills`. Names below agree with the current build’s English labels.

| ID | Name | ID | Name |
|---|---|---|---|
| `air` | Air tanks | `cargo` | Cargo hold |
| `compact` | Compactor | `jet` | Jetpack |
| `legs` | Boots | `yield` | Refining |
| `buyers` | Buyers | `luck` | Luck |
| `tether` | Tether | `scan` | Mineral scanner |
| `lamp` | Searchlight | `phones` | Headphones |
| `nav` | Landing navigator | `hop` | Hop |

These values are levels, including features represented by a 0/1 level. `skills.hop` requires `skills.nav` at 1. Both browser and API validate proposed values together, regardless of edit order. Unrelated edits preserve an existing inconsistent pair, and Hop can always be turned off to repair it. Sliders and switches use the [documented ranges](#editable-limits). The editor does not silently clamp preexisting levels.

### Charges and gear

| Path / ID | Meaning |
|---|---|
| `charges` | Carried basic mining charges |
| `gear.shaped` | Shaped charge count |
| `gear.rig` | Mining rig count |
| `gear.quake` | Shaker charge count |
| `gear.singularity` | Singularity count |
| `gear.beacon` | Beacon count |
| `gear.booster` | Booster charge count |
| `gear.heavy` | Heavy charge count |
| `chargeUps.blast` | Blast radius upgrade level |
| `chargeUps.stock` | Stock upgrade level |
| `chargeUps.auto` | 0 not purchased; 1 enabled; 2 purchased, off |
| `chargeUps.free` | Free charge refill upgrade, levels 0–2 |
| `chargeUps.boost` | Per-type Overcharge levels |

`chargeUps.boost` supports `charge`, `heavy`, `shaped`, `quake`, and `singularity`, each at levels 0–3. A missing member of an existing object means level 0 and can be created on edit. A missing/null/non-object parent is left untouched. Unknown members are preserved. Each level adds 10% to the relevant blast effect; it also contributes to the hardness check where that charge uses one. Boosters, rigs, and beacons have no Overcharge control.

### Drones

`drones` contains owned IDs `digger`, `miner`, `oxygen`, and `sapper`, mapped to Digger, Prospector, Oxygen drone, and Sapper. `droneUps.<id>` contains:

| Upgrade ID | Inferred meaning |
|---|---|
| `power` | Digging power |
| `rate` | Work/attack rate |
| `range` | Working range |
| `blast` | Explosion strength/radius |
| `reload` | Reload/refill speed |
| `tank` | Oxygen/tank capacity |
| `swarm` | Number/group upgrade |

Not every property is active for every drone; a zero-valued property may be unused. The UI exposes only the documented combinations in [editable limits](#editable-limits). Unused upgrade properties are preserved. The **Drones** section edits `drones` ownership and `droneOff`, interpreted as the list of individually disabled drone IDs. Both lists must already exist as valid arrays to expose their controls. Unknown IDs cannot be added or removed. Ownership changes preserve upgrades, switch preferences, and the global `shipDrones` switch. The interface disables individual controls for unowned drones and shows when the master switch prevents launch.

## Ship modules and controls

`slots` contains six ordered module positions in the current build. UI Mount 1 is JSON index 0. **JSON `null` means empty.** `slotsOpen` identifies unlocked mounts; the editor preserves it and disables locked mounts. If absent, only the first mount is treated as open, matching the default save. Invalid unlock counts leave mounts read-only. Removing or installing a module does not adjust `stored` inventory or charge credits.

| Module ID | Build-verified English name |
|---|---|
| `turret` | Turret |
| `autocannon` | Autocannon |
| `oxygen` | Air generator; distinct from the oxygen drone |
| `seismic` | Seismic cannon |
| `railgun` | Railgun |
| `driver` | Mass driver |
| `rockets` | Rockets |
| `beam` | Laser beam |
| `strike` | Orbital strike |
| `collapsar` | Collapsar |

`tractor` is now a separate boolean system, not a mount option. The game migrates legacy tractor modules; the editor preserves existing legacy values until deliberately replaced. Unknown module IDs already mounted remain selectable in that position. `stored.<id>` is the corresponding unequipped module count. `gunUps.caliber`, `.power`, `.rate`, and `.hold` are Caliber, Firepower, Rate of fire, and Ship hold levels, all capped at 10.

`panels` is a 0–5 Solar panels level. Gun-battery capacity is `300 + 20 × panels`, reaching 400. `gunCharge` is a separate 0–1 charge fraction and is preserved; the slider does not refill the battery. `gunDug` and `gunOrder` remain untouched.

All listed modules except Air generator support per-mount firing controls. The game stores zero-based mount indices in these arrays:

| Saved array | Meaning when the mount is listed |
|---|---|
| `gunOff` | Gun disabled |
| `gunAlt` | Secondary manual trigger |
| `gunAuto` | Select its own targets |
| `gunFollow` | Follow the sight and fire automatically |

An index absent from the three mode lists uses the primary manual trigger. If old data overlaps, the display follows the game’s precedence: automatic targeting, follow-sight, secondary, primary. Changing a mode removes that index from the other mode lists. Enabling/disabling a gun changes only its `gunOff` membership. Other indices, including unknown ones, remain intact. Missing lists default to empty; malformed lists block mount/control edits.

Changing or clearing a mount resets its membership in all four control lists, matching the game. Review explains this reset. Save a module change before setting its new firing controls. The `guns.<index>.enabled` and `.mode` paths are editor API controls only; no `save.guns` object is created. `gunChain` sequences eligible manually aimed guns instead of a salvo; continuous beams have separate behavior. `shipGuns` remains the master switch.

## Museum, finds, and supplies

`museum.artifacts` is a list of string IDs. The entries below are examples, with descriptions inferred from their IDs rather than confirmed achievement or inventory display text.

| ID | Interpretation | ID | Interpretation |
|---|---|---|---|
| `horseshoe` | Horseshoe | `ice_cream` | Ice cream |
| `golf_ball` | Golf ball | `teaspoon` | Teaspoon |
| `lava_lamp` | Lava lamp | `black_cat` | Black cat |
| `anti_duck` | Anti-duck | `mosquito` | Mosquito |
| `gold_pickaxe` | Golden pickaxe | `safe` | Safe |
| `ufo` | UFO | `little_planet` | Little planet |
| `dino` | Dinosaur | `monolith` | Monolith |
| `cat_box` | Cat box | `mars_heli` | Mars helicopter |
| `tool_bag` | Tool bag | `lunokhod` | Lunokhod rover |
| `dino_diary` | Dinosaur diary | `captcha` | CAPTCHA |
| `sputnik` | Sputnik | `lootbox` | Loot box |
| `duck` | Duck | `vhs` | VHS tape |
| `voyager_record` | Voyager record | `cart` | Cart |
| `chair` | Chair | `gnome` | Gnome |
| `matchbox` | Matchbox | `coin` | Coin |
| `glove` | Glove | `plaque` | Plaque |
| `camera` | Camera | `sign_404` | 404 sign |
| `rtg` | Radioisotope generator | `sock` | Sock |
| `dino_egg` | Dinosaur egg | `roadster` | Roadster |

Collection IDs are not enough to place a physical object on the ship. `deckProps` contains object transforms and other placement state. The editor does not invent museum objects or achievement unlocks from these names.

`supply` contains ship-purchase IDs. Inferred descriptions: `repair` = repair equipment, `wand` = cleaning wand, `bot` = cleaning bot, `vac` = vacuum, `foosball` = foosball table, `fish` = aquarium/fish, `award` = award, `lights` = lights, `bins` = bins, `clock` = clock, `cooler` = cooler, `globe` = globe, `sticker` = sticker, `rug` = rug, `darts` = darts, `lamp` = lamp, `tree` = tree. Ownership may have related state elsewhere.

`scopeSeen` records telescope observation IDs. IDs include `crowd`, `council`, `band`, `orion`, `ring`, `flags`, `farside`, `border`, `pleiades`, `andromeda`, `crab`, `sombrero`, `helix`, `whirlpool`, `horsehead`, `quintet`. Familiar astronomy names can be read literally; the narrative scenes behind the others were not verified. `progress.scope` is a separate, shorter achievement-progress list.

## Contracts, years, and statistics

`contract` has `day`, `kind`, `mat`, `n`, `reward`, and `done`. Inferred: day issued, contract type, material ID, required quantity, reward, completion flag. Do not treat `mat: 0` in a ship contract as proof of an ore name.

`post` can be an object or `null`. The object has `offers`, `rock`, `done`, `vol`, `paid`, `made`, and `cleared`. Offers/current rock contain IDs, seeds, shapes, material profiles, sizes, volumes, rewards, distances, and display codes. A contract `id` is a contract record ID, not a universal item ID.

Profile IDs observed: `core`, `crystal`, `gold`, `ice`, `iron`. Size IDs observed: `small`, `mid`, `big`, plus special IDs `bigguy`, `verybigguy`, `popcorn`, `ten`; these are not all a simple ordered size scale.

### Completed asteroid types

The **Asteroids** section edits `save.post.cleared`, the completion list for built-in postgame contract types. There are 18 types: 14 ordinary shapes, two swarms, and two giants. The names below match the game’s English labels. See [Wikily's contract catalog](https://wikily.gg/no-asteroids/contracts/clients) and [WikiTactics' contract shapes](https://noasteroids.wikitactics.com/asteroids-and-ores/) for descriptions.

| Save ID | Display name | Type |
|---|---|---|
| `duck` | Rubber Duck | Shape |
| `donut` | Donut | Shape |
| `dumbbell` | Dumbbell | Shape |
| `snowman` | Snowman | Shape |
| `bone` | Bone | Shape |
| `heart` | Heart | Shape |
| `mushroom` | Toadstool | Shape |
| `banana` | Banana | Shape |
| `dice` | Die | Shape |
| `smiley` | Smiley | Shape |
| `cat` | Kitty | Shape |
| `saucer` | Saucer | Shape |
| `tooth` | Tooth | Shape |
| `burger` | Burger | Shape |
| `popcorn` | Popcorn | Swarm |
| `ten` | The Ten | Swarm |
| `bigguy` | Big Guy | Giant |
| `verybigguy` | Very Big Guy | Giant |

Check or uncheck individual entries, use **Mark all complete**, or **Clear known completions**, then review and save. Existing unknown IDs are shown and retained by both the interface and the write API. New unknown IDs are rejected. An existing empty array is editable; missing, null, or malformed lists are left untouched. Workshop maps are separate content and are not offered as these built-in completion types.

Only `post.cleared` changes: `post.rock`, `offers`, `done`, `vol`, `paid`, `made`, `clearedPast`, achievements, and world bytes remain intact. Marking a type complete does not destroy the current asteroid, finish the active contract, pay rewards, or advance a year. Backups and restoration cover this edit in the same way as other fields.

### Years and statistics

`year`, `yearTop`, `clearedPast`, `boons`, `boonYears`, and `boonOffer` belong to year/New Game+ state. Boon IDs `luck`, `yield`, `rate`, and `buyers` suggest Luck, Refining/yield, work rate, and Buyers respectively. Exact effects and dependencies are unverified. Editing the year alone could desynchronize the asteroid, contracts, and bonuses; it is intentionally preserved.

`stats` includes `hits`, `volPlayer`, `volShip`, `volCrew`, `ore`, `earned`, `blackouts`, `seconds`, and `orders`. `avg` has `earned`, `dug`, `own`, `traveled`, `debris`, and `ship`. `dugLog` is a per-shift/day-like history containing numbers and nulls. These are historical counters, not spendable credits.

`tally.shift` and `tally.rock` use source-prefixed keys. Source prefixes: `t.` = tool, `d.` = drone, `m.` = ship module, `c.` = charge/gear. Examples `t.slicer`, `d.miner`, `m.beam`, and `c.shaped` associate with the corresponding IDs above. `x` is an unresolved source; `tally.of` is an opaque context identifier, not an item ID.

## Other campaign fields

The fields below are preserved. Descriptions are inferred unless stated otherwise; these values are not editable inventory quantities.

| Keys | Role / uncertainty |
|---|---|
| `version`, `rev` | Save schema markers |
| `seed`, `runId` | Campaign generation/identity; do not change independently of world |
| `day` | Campaign day, tied to story and simulation |
| `relaxed`, `hard`, `sandbox`, `noBlackouts` | Mode and rule state; `relaxed` can be numeric |
| `blackoutDay`, `metals`, `heart`, `beds` | Mode/content compatibility markers; exact rules unverified |
| `shipTime` | Ship clock and narrative state; includes `elapsed`, `skipped`, `radioOff`, `answeredDay`, `said`, `nights`, `hungerTold`, `story` |
| `shipTime.story` | `woke`, `next`, `active`, `after`, `afterDay`, `promised`, `vowed`, `broken`, `folded`, `overDay`, `critical`; narrative state, no verified enum map |
| `coreMet`, `layersMet`, `crewMet` | Encounter/discovery markers; layers are numeric IDs |
| `peak` | Peak credits / wealth-like tracker |
| `fresh`, `freshTools`, `tabsSeen`, `passed` | Shop/tutorial seen-state; `passed` groups trade/workshop/suit/service/engineering/bets/supply |
| `passed` entries such as `module:turret@0` | Module-prefixed shop key with a suffix; `@` meaning unverified, not assumed to be quantity |
| `deepest`, `eventDay`, `flareDay`, `stormDay`, `probeDay` | Depth and event history markers |
| `landing`, `lastSite` | Landing/site identifiers, not item IDs |
| `news` | News state/index |
| `burst`, `smashed`, `beacons` | World-related event/object collections; element meaning not fully verified |
| `ending`, `impactSeen`, `left`, `leftVol` | Ending/impact and remaining-world state |
| `shipTips`, `learned` | Tutorial progress; entries such as ship, mine, scan, sell refer to lessons |
| `coffeeDay`, `aidDay`, `mealDay`, `showerDay`, `massageDay`, `restDay`, `restKind` | Consumable/service/rest state; exact enums and cooldown effects unverified |
| `wash`, `clean`, `washBuff` | Cleaning masks and progress; includes embedded image/base64 data, preserved |
| `crew`, `crewMax`, `ownBuilds`, `crewBuilds` | Co-op capacity context, record count, separate-gear option, and per-player builds; see capacity rules above. Preserved. |
| `pcPrize` | Ship-computer prize IDs; observed `snake100` suggests a Snake score reward |
| `plants` | Coordinate-like keys and numeric state; keys are locations, not universal IDs |
| `vacPet`, `vacKick`, `fish` | Vacuum interaction and aquarium state; fish has `fed`, `light`, `air` |
| `deckTape`, `phonesTape`, `phonesReal` | Music selection/state; exact tape-number titles unverified |
| `anchorSeen` | Anchor discovery/seen marker |
| `deckProps` | Poses and object placement/state; transform arrays must not be treated as inventory quantities |
| `wc` | Bathroom state; `clogged`, `curtain`, `blind` booleans |
| `alert`, `night` | Ship/environment state |
| `sendoffs`, `antimatterCards`, `calls` | Event/progression counters; calls include `guns`, `gunsAgain` |
| `bets` | Bookmaker state: `city`, `seed`, `list`, `result`, `open`, `seen` |
| `play` | Playtime and per-day log; includes `total`, `ship`, `run`, `log` |
| `mods`, `modded`, `gunsAway`, `modGrid` | Mod/content compatibility state |

The UI presents `lampOff` as **Searchlight enabled** and `anchorOff` as **Anchor enabled**: On writes `false`, Off writes `true`. Review and restore previews apply the same inverse display. Other editable boolean switches retain their normal polarity. Their detailed gameplay effects have not been independently measured.

### Achievement and progress identifiers

The editor preserves all of these. Their presence in a cloud file does not prove Steam has awarded the corresponding achievement, and changing the file is not a supported achievement-unlock mechanism.

Identifier families and inferred meanings:

- Milestones: `first_sale`, `first_find`, `first_gun`, `order`, `orders_10`, `finds_10`, `finds_all`, `earned_1m`, `earned_3m`, `own_1m`, `day_30`, `year_2`. The suffix suggests a threshold, but the triggering conditions are not fully verified.
- Asteroid destruction: `destroyed_1`, `destroyed_10`, `destroyed_25`, `destroyed_50`, `destroyed_75`, `destroyed_90`; likely percentage milestones, not counts of asteroids.
- Equipment or mechanics: `drill`, `laser`, `plasma`, `swarm`, `hammer`, `jetpack`, `tether`, `tools`, `drone`, `drones`, `slots`, `beacon`, `charges`, `tractor`, `pilot`, `airtime`, `combo`, `ride`, `pad`, `deep`, `core`, `antimatter`, `minerals`.
- Ship activities: `coffee`, `paint`, `wash`, `sleep`, `arcade`, `meal`, `clog`, `gravity`, `alert`, `vac_pet`, `vacuum`, `clean`, `plants`, `massage`, `shower`.
- Story/mode/events: `gas`, `blackout`, `no_blackouts`, `hard`, `ending_saved`, `overtime`, `destruct`, `events`, `rich`, `scope`, `tapes`.
- Collection sets: `set_depths`, `set_fiction`, `set_orbit`, `set_internet`, `set_lostfound`, `set_dinos`, `set_history`; the membership of each set is not inferred from its name alone.

`progress.tapes` contains string numerals (not numeric JSON values). `progress.events` observed IDs: `meteors`, `flare`, `storm`, `probe`, `vein`. `progress.charges` uses `charge`, `shaped`, `rig`, `quake`, `singularity`. These arrays track categories of progress and must not be substituted for inventory lists.

## What is world.b64?

It is **base64-encoded binary world state**, not a base64 JSON save. The decoded layout is:

```text
offset 0       4 bytes: unsigned little-endian JSON-header byte length
offset 4       that many bytes: UTF-8 JSON header
next           binary chunks, each length given by header.sizes
```

Header keys:

| Key | Interpretation |
|---|---|
| `checkpoint` | UUID-like checkpoint identifier; no cross-field relationship established |
| `stamp` | Exactly matches `save.json` wrapper `world` |
| `n` | Voxel grid side length |
| `seed` | Must match `save.post.rock.seed` when present, otherwise `save.seed` |
| `totalVol` | Volume metadata; units/relationship to current remaining volume unverified |
| `padOut`, `relief` | Generation/layout settings; exact meaning unverified |
| `bodies` | Detached-body records; may be empty |
| `sizes` | Compressed byte length of each following chunk; sum equals payload length |

The chunks use **raw DEFLATE** (no gzip or zlib wrapper). There are two chunks for the main grid, followed by two for each body. Each expanded chunk contains `n³` bytes for its associated grid/body. The second stream contains values consistent with material IDs; the first likely encodes a second voxel property such as density or damage, but its precise interpretation and axis ordering are unresolved. There is no justification for changing individual bytes using this editor.

Body records include `n`, `origin`, `pos`, `quat`, `vel`, `spin`, `ship`, `by`, and `asleep`: inferred grid size, origin, position, quaternion rotation, velocity, spin, source flag, source ID, and sleeping state. Source strings such as `m.strike` and `m.collapsar` match the tally prefix convention above. Some properties may have additional semantics.

The editor decodes and validates only the bounded header, base64 stream, payload lengths, timestamp pairing, and the saved asteroid seed when present. It does **not** inflate the payload at runtime or claim to validate its physics. It backs up world files byte for byte. A changed world requires a correctly matched save and world together; preserve `world`, `stamp`, and checkpoint-related data unless the game's own rules are understood.

## Backup previews

Backup manifests include the original campaign name, day, year, credits, and mode summary alongside file checksums. Metadata comes from the archived bytes before editing. Old manifests without a summary remain supported. A preview verifies the archive and checks the current save/world fingerprint without writing or creating a backup. It compares all saved data except the wrapper timestamp (which is advanced separately), shows up to 100 differences, abbreviates long values, and reports paired-world replacement or removal. Restoring replaces the whole saved pair and rechecks it before writing; this is not a selective restore of the previewed rows.
