const $grid = $('#grid');
const $empty = $('#empty');
const $stat = $('#stat');
const $search = $('#search');
const $tabs = $('#tabs');
const $overlay = $('#overlay');
const $dtitle = $('#dtitle');
const $dbody = $('#dbody');
let WORLDS = [];
let AGE = 'all';
let LOAD_ERROR = null;

function n(v){ return (v===null||v===undefined)?'—':v; }

function pill(text, cls){
  return $('<span>', { class: cls ? 'pill ' + cls : 'pill', text: text });
}

function sect(title, ...content){
  return $('<div>', { class: 'sect' }).append($('<h3>', { text: title }), ...content);
}

function kv(obj){
  return $('<div>', { class: 'kv' }).append(Object.entries(obj).map(([k,v]) => [
    $('<div>', { class: 'k', text: k }),
    $('<div>', { text: v }),
  ]).flat());
}

function message(text){
  return $('<div>', { class: 'empty', text: text });
}

async function load(){
  try {
    const r = await fetch('/list');
    if(!r.ok) throw new Error('HTTP ' + r.status);
    const d = await r.json();
    if(!Array.isArray(d.worlds)) throw new Error('unexpected /list response');
    WORLDS = d.worlds;
    LOAD_ERROR = null;
  } catch(e){
    WORLDS = [];
    LOAD_ERROR = (e && e.message) ? e.message : 'request failed';
  }
  $stat.text(LOAD_ERROR ? 'failed to load the world list: ' + LOAD_ERROR
                        : WORLDS.length + ' worlds');
  buildTabs();
  render();
}

function buildTabs(){
  const ages = [...new Set(WORLDS.map(w=>w.age||''))].sort((a,b)=>{
    const na=parseInt(a), nb=parseInt(b);
    if(!isNaN(na)&&!isNaN(nb)) return na-nb;
    return String(a).localeCompare(String(b));
  });
  if(AGE!=='all' && !ages.includes(AGE)) AGE='all';
  const opts = [['all','all ages']].concat(ages.map(a=>[a, 'age '+a]));
  $tabs.empty();
  for(const [val,label] of opts){
    const cnt = val==='all'?WORLDS.length:WORLDS.filter(w=>(w.age||'')===val).length;
    $('<button>', { class: 'tab', text: label + ' (' + cnt + ')' })
      .toggleClass('active', AGE===val)
      .on('click', () => { AGE=val; buildTabs(); render(); })
      .appendTo($tabs);
  }
}

function stat(value, label){
  return $('<span>').append($('<b>', { text: n(value) }), ' ' + label);
}

function card(w){
  return $('<div>', { class: 'card' })
    .append(
      $('<div>', { class: 'name', text: n(w.world_name) }),
      $('<div>', { class: 'slug', text: w.slug }),
      $('<div>', { class: 'row' }).append(
        w.has_legends ? pill('legends ✓', 'legends') : pill('catalog only', 'nolegends'),
        w.age ? pill('age ' + w.age) : null,
        pill(n(w.preset)),
      ),
      $('<div>', { class: 'row' }).append(
        stat(w.civs, 'civs'),
        stat(w.sites, 'sites'),
        stat(w.population, 'pop'),
      ),
    )
    .on('click', () => openWorld(w.slug));
}

function render(){
  const q = $search.val().trim().toLowerCase();
  const list = WORLDS.filter(w =>
    (AGE==='all' || (w.age||'')===AGE) &&
    (!q || (w.world_name||'').toLowerCase().includes(q) || (w.slug||'').toLowerCase().includes(q)));
  $grid.empty().append(list.map(card));
  $empty.toggle(list.length === 0);
}
$search.on('input', render);

function closeOverlay(){ $overlay.removeClass('open'); }
$('#close').on('click', closeOverlay);
$overlay.on('click', e => { if(e.target===$overlay[0]) closeOverlay(); });

function actions(slug){
  const q = encodeURIComponent(slug);
  const $msg = $('<span>', { class: 'action-msg' });

  const $select = $('<button>', { class: 'select-btn', text: "▶ send to Lucia's machine" })
    .on('click', async () => {
      $msg.text('selecting…');
      try {
        const r = await fetch('/select?slug='+q, {method:'POST'});
        $msg.text(r.ok ? '✓ selected (world downloader will pick it up)' : 'failed: '+r.status);
      } catch(e){ $msg.text('failed'); }
    });

  const $delete = $('<button>', { class: 'select-btn delete', text: '✗ delete' })
    .on('click', async () => {
      if(!confirm('Delete this world? This cannot be undone.')) return;
      $msg.text('deleting…');
      try {
        const r = await fetch('/delete?slug='+q, {method:'POST'});
        if(r.ok){
          $msg.text('✓ deleted');
          load();
          closeOverlay();
        }
        else { $msg.text('failed: '+r.status); }
      } catch(e){ $msg.text('failed'); }
    });

  const $download = $('<a>', {
    class: 'select-btn download',
    href: '/save?slug='+q, download: '', text: '⬇ download save',
  });

  return $('<div>').append($select, ' ', $delete, ' ', $download, ' ', $msg);
}

function populationTable(byRace){
  const races = Object.keys(byRace).sort((a,b)=>byRace[b]-byRace[a]);
  const max = Math.max(...races.map(r=>byRace[r]));
  return $('<table>', { class: 'races' }).append(races.map(r =>
    $('<tr>').append(
      $('<th>', { text: r }),
      $('<td>', { text: byRace[r] }).append(
        $('<div>', { class: 'bar' }).append($('<i>').css('width', (byRace[r]/max*100).toFixed(1)+'%')),
      ),
    )));
}

function siteTypesTable(types){
  return $('<table>', { class: 'site-types' }).append(Object.entries(types).sort((a,b)=>b[1]-a[1]).map(([k,v]) =>
    $('<tr>').append($('<th>', { text: k }), $('<td>', { text: v }))));
}

function civ(cv){
  const $civ = $('<div>', { class: 'civ' }).append(
    $('<div>', { class: 'hd', text: n(cv.name) + ' ' }).append($('<span>', { class: 'race', text: '— ' + n(cv.race) })),
  );
  for(const r of cv.rulers||[]){
    const reign = r.reign_began!=null ? ' (reign ' + r.reign_began + ')' : '';
    const list = r.list ? ' · ' + r.list : '';
    $civ.append($('<div>', { class: 'fig', text: '♛ ' + n(r.name) + reign + list }));
  }
  for(const d of cv.deities||[]){
    $civ.append($('<div>', { class: 'deity', text: '✦ ' + n(d.name) + ' — ' + n(d.domains) }));
  }
  return $civ;
}

async function openWorld(slug){
  $dtitle.text(slug);
  $dbody.empty().append(message('loading…'));
  $overlay.addClass('open');
  let c;
  try {
    const r = await fetch('/world?slug='+encodeURIComponent(slug));
    if(!r.ok) throw new Error(r.status);
    c = await r.json();
  }
  catch(e){ $dbody.empty().append(message('failed to load.')); return; }
  $dtitle.text(c.world_name || slug);

  const p = c.params||{}, s = c.seeds||{}, pop = c.population||{}, sites = c.sites||{};
  const sup = p.supernatural||{};
  const byRace = pop.by_race||{};
  const types = sites.types||{};
  const civs = c.civs||[];
  const world = WORLDS.find(w => w.slug === slug);
  const hasMap = !world || world.has_map !== false;

  $dbody.empty().append(
    actions(slug),
    sect('World', kv({
      'universe':n(c.universe),'preset':n(p.preset_title),'dimensions':n(p.dimensions),
      'end year':n(p.end_year),'df version':n(p.df_version),'site cap':n(p.site_cap),
      'seed':n(s.seed),'history seed':n(s.history_seed),'name seed':n(s.name_seed),'creature seed':n(s.creature_seed)
    })),
    sect('World Map', hasMap
      ? $('<img>', {
          class: 'mapimg', src: '/map?slug='+encodeURIComponent(slug), alt: 'world map', loading: 'lazy',
        })
      : message('no map for this world.')),
    sect('Population & Sites',
      kv({'world population':n(pop.world),'site count':n(sites.count),'site cap':n(p.site_cap)}),
      Object.keys(byRace).length ? populationTable(byRace) : null,
      Object.keys(types).length ? siteTypesTable(types) : null,
    ),
    Object.keys(sup).length ? sect('Supernatural caps', kv(sup)) : null,
    civs.length ? sect('Civilizations (' + civs.length + ')', civs.map(civ)) : null,
  );
}

load();
