#!/usr/bin/env python3
import json
import os
import re
import sys

# AI generated regexes; these are brittle I know. This will likely need fixed on future versions.
# Much of this project is effectively chipping away at the DF logs to get this working.
CIV_RACES = {"Dwarves", "Elves", "Humans", "Goblins", "Kobolds"}
CIV_HEADER_RE = re.compile(r"^(?P<name>.+?),\s*(?P<race>[A-Za-z ]+)$")
DEITY_RE = re.compile(r"^\s+(?P<name>.+?),\s*(?:deity|force):\s*(?P<domains>.+)$")
LIST_HEADER_RE = re.compile(r"^\s+(?P<title>[A-Za-z -]+?)\s+List\s*$")
FIGURE_RE = re.compile(r"^\s+\[\*\*?\]\s+(?P<body>.+)$")
FIGURE_META_RE = re.compile(
    r"^(?P<name>.+?)\s+\(b\.\s*(?P<birth>[0-9?]+)"
    r"(?:,?\s+d\.\s*(?P<death>[0-9]+))?"
    r"(?:,\s*Reign Began:\s*(?P<reign>[0-9]+))?\)"
    r"(?:,\s*(?P<rest>.*))?$"
)
POP_RE = re.compile(r"^\s+(?P<n>[0-9]+)\s+(?P<race>[A-Za-z ]+?)\s*$")
SITE_RE = re.compile(r"^(?P<n>[0-9]+):\s+(?P<body>.+)$")
SITE_KIND_RE = re.compile(r",\s*(?P<kind>[^,\"]+?)\s*$")
GAMELOG_SEED_RE = re.compile(
    r"^\s*(?P<label>History|Creature|Name)?\s*Seed:\s*(?P<token>[A-Za-z0-9]+)\s*$",
    re.IGNORECASE,
)

def read_text(path):
    with open(path, "rb") as f:
        return f.read().decode("latin1", errors="replace")


def find_one(world_dir, suffix):
    for name in sorted(os.listdir(world_dir)):
        if name.endswith(suffix):
            return os.path.join(world_dir, name)
    return None


def split_lines(text):
    text = text.replace("\r\n", "\n").replace("\r", "\n")
    return text.split("\n")


def parse_params(world_dir):
    path = find_one(world_dir, "world_gen_param.txt")
    params = {}
    if not path:
        return params
    text = read_text(path)
    m = re.search(r"Created in DF v?([0-9.]+)\.", text)
    if m:
        params["df_version"] = m.group(1)
    for tag, val in re.findall(r"\[([A-Z_]+):([^\]]*)\]", text):
        params.setdefault(tag, val)
    return params


def param(params, key, default=None):
    return params.get(key, default)


def parse_seeds(world_dir):
    """Return the four seed tokens from gamelog.txt as strings (or None)."""
    seeds = {"seed": None, "history_seed": None, "name_seed": None, "creature_seed": None}
    path = find_one(world_dir, "gamelog.txt")
    if not path:
        return seeds
    for line in split_lines(read_text(path)):
        m = GAMELOG_SEED_RE.match(line)
        if not m:
            continue
        label = (m.group("label") or "").lower()
        key = {
            "history": "history_seed",
            "creature": "creature_seed",
            "name": "name_seed",
            "": "seed",
        }[label]
        if seeds[key] is None:
            seeds[key] = m.group("token")
    return seeds


# Process the history file; this is line by line to match what DF outputs.
# It's not clean, but really can't be given the lack of an API for this.
def parse_history(world_dir):
    path = find_one(world_dir, "world_history.txt")
    out = {
        "world_name": None,
        "universe": None,
        "civs": [],
    }
    if not path:
        return out
    lines = split_lines(read_text(path))

    # line 0 = world name, line 1 = universe, line 2 = blank
    if len(lines) > 0 and lines[0].strip():
        out["world_name"] = lines[0].strip()
    if len(lines) > 1 and lines[1].strip():
        out["universe"] = lines[1].strip()

    cur_civ = None
    cur_list = None
    for raw in lines[2:]:
        line = raw.rstrip()
        if not line.strip():
            continue

        # Civ header? (flush-left "<name>, <Race>" with a known civ race)
        m = CIV_HEADER_RE.match(line)
        if m and m.group("race").strip() in CIV_RACES and not line.startswith(" "):
            cur_civ = {
                "name": m.group("name").strip(),
                "race": m.group("race").strip(),
                "deities": [],
                "rulers": [],
            }
            out["civs"].append(cur_civ)
            cur_list = None
            continue

        if cur_civ is None:
            # still in the leading creature-census block; skip
            continue

        # Deity line (indented)
        m = DEITY_RE.match(line)
        if m:
            cur_civ["deities"].append(
                {"name": m.group("name").strip(), "domains": m.group("domains").strip()}
            )
            continue

        # List section header (" monarch List")
        m = LIST_HEADER_RE.match(line)
        if m and line.startswith(" "):
            cur_list = m.group("title").strip()
            continue

        # Figure line ("  [*] ...")
        m = FIGURE_RE.match(line)
        if m:
            fig = parse_figure(m.group("body"))
            fig["list"] = cur_list
            cur_civ["rulers"].append(fig)
            continue

    return out


def parse_figure(body):
    fig = {
        "name": None,
        "birth": None,
        "death": None,
        "reign_began": None,
        "detail": None,
        "children": None,
        "worshipped": None,
    }
    m = FIGURE_META_RE.match(body)
    if m:
        fig["name"] = m.group("name").strip()
        b = m.group("birth")
        fig["birth"] = None if b is None or "?" in b else int(b)
        d = m.group("death")
        fig["death"] = None if d is None else int(d)
        r = m.group("reign")
        fig["reign_began"] = None if r is None else int(r)
        fig["detail"] = (m.group("rest") or "").strip() or None
    else:
        fig["name"] = body.strip()
    return fig


def parse_sites(world_dir):
    path = find_one(world_dir, "world_sites_and_pops.txt")
    out = {
        "population_by_race": {},
        "world_population": None,
        "num_sites": None,
        "site_types": {},
        "notable_sites": [],
    }
    if not path:
        return out
    lines = split_lines(read_text(path))

    in_pop = False
    in_sites = False
    site_count = 0
    cur_site = None

    for raw in lines:
        line = raw.rstrip()
        stripped = line.strip()
        if not stripped:
            continue

        if stripped == "Civilized World Population":
            in_pop = True
            continue
        if stripped == "Sites":
            in_pop = False
            in_sites = True
            continue

        if in_pop:
            mt = re.match(r"^Total:\s*([0-9]+)$", stripped)
            if mt:
                out["world_population"] = int(mt.group(1))
                in_pop = False
                continue
            m = POP_RE.match(line)
            if m:
                out["population_by_race"][m.group("race").strip()] = int(m.group("n"))
            continue

        if in_sites:
            m = SITE_RE.match(line)
            if m:
                site_count += 1
                cur_site = parse_site(m.group("n"), m.group("body"))
                kind = cur_site["kind"] or "unknown"
                cur_site["kind"] = kind
                out["site_types"][kind] = out["site_types"].get(kind, 0) + 1
                # keep only "interesting" (non-cave) sites in the high-level digest
                if kind not in ("cave",):
                    out["notable_sites"].append(cur_site)
                continue
            # detail line (population / owner / creatures) — skip for high-level catalog
            continue

    out["num_sites"] = site_count
    return out


def parse_site(num, body):
    """Parse 'Fok shavuz, \"Hungermines\", cave' -> dict."""
    site = {"n": int(num), "name": None, "desc": None, "kind": None}
    # quoted description, if present
    qm = re.search(r'"(?P<desc>[^"]*)"', body)
    if qm:
        site["desc"] = qm.group("desc")
    # kind = trailing comma segment after the last quote (or end)
    km = SITE_KIND_RE.search(body)
    if km:
        site["kind"] = km.group("kind").strip()
    # name = text before the first quote or first comma
    name = body.split('"')[0].split(",")[0].strip()
    site["name"] = name or None
    return site


# Generate what we got from string parsing into a usable json for the catalog viewer
def build_catalog(world_dir):
    params = parse_params(world_dir)
    history = parse_history(world_dir)
    sites = parse_sites(world_dir)
    seeds = parse_seeds(world_dir)

    def seed_or_param(key, pkey):
        if seeds.get(key) is not None:
            return seeds[key]
        v = param(params, pkey)
        return None if v is None else str(v)

    catalog = {
        "schema": "dfworldgen.catalog/v1",
        "world_name": history.get("world_name"),
        "universe": history.get("universe"),
        "seeds": {
            "seed": seed_or_param("seed", "SEED"),
            "history_seed": seed_or_param("history_seed", "HISTORY_SEED"),
            "name_seed": seed_or_param("name_seed", "NAME_SEED"),
            "creature_seed": seed_or_param("creature_seed", "CREATURE_SEED"),
        },
        "params": {
            "df_version": params.get("df_version"),
            "preset_title": param(params, "TITLE"),
            "dimensions": param(params, "DIM"),
            "end_year": as_int(param(params, "END_YEAR")),
            "civ_number": as_int(param(params, "TOTAL_CIV_NUMBER")),
            "site_cap": as_int(param(params, "SITE_CAP")),
            "supernatural": {
                "megabeasts": as_int(param(params, "MEGABEAST_CAP")),
                "semimegabeasts": as_int(param(params, "SEMIMEGABEAST_CAP")),
                "titans": as_int(param(params, "TITAN_NUMBER")),
                "demons": as_int(param(params, "DEMON_NUMBER")),
                "night_trolls": as_int(param(params, "NIGHT_TROLL_NUMBER")),
                "bogeymen": as_int(param(params, "BOGEYMAN_NUMBER")),
                "nightmares": as_int(param(params, "NIGHTMARE_NUMBER")),
                "vampires": as_int(param(params, "VAMPIRE_NUMBER")),
                "werebeasts": as_int(param(params, "WEREBEAST_NUMBER")),
            },
        },
        "population": {
            "world": sites.get("world_population"),
            "by_race": sites.get("population_by_race"),
        },
        "sites": {
            "count": sites.get("num_sites"),
            "types": sites.get("site_types"),
            "notable": sites.get("notable_sites"),
        },
        "civs": history.get("civs"),
    }
    return catalog


def as_int(v):
    if v is None:
        return None
    try:
        return int(v)
    except (ValueError, TypeError):
        return None


def main(argv):
    args = [a for a in argv[1:] if not a.startswith("--")]
    write = "--write" in argv
    if not args:
        print("usage: parse_world.py <world_dir> [--write]", file=sys.stderr)
        return 2
    world_dir = args[0]
    if not os.path.isdir(world_dir):
        print(f"parse_world.py: {world_dir}: no such directory", file=sys.stderr)
        return 2
    catalog = build_catalog(world_dir)
    text = json.dumps(catalog, indent=2, ensure_ascii=False)
    if write:
        out_path = os.path.join(world_dir, "catalog.json")
        with open(out_path, "w", encoding="utf-8") as f:
            f.write(text + "\n")
        print(f"[parse] wrote {out_path}", file=sys.stderr)
    else:
        print(text)
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
