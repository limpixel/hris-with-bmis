import type { OrgRefItem, OrgUnit, UnitNode } from '../types/organization';

export function buildUnitTree(units: OrgUnit[]): UnitNode[] {
  const nodes = new Map<string, UnitNode>();
  for (const unit of units) nodes.set(unit.id, { ...unit, children: [] });

  const roots: UnitNode[] = [];
  for (const node of nodes.values()) {
    const parent = node.parentUnitId ? nodes.get(node.parentUnitId) : undefined;
    if (parent && parent !== node) parent.children.push(node);
    else roots.push(node);
  }

  const sort = (list: UnitNode[]): UnitNode[] => {
    list.sort((a, b) => a.name.localeCompare(b.name, 'id'));
    for (const node of list) sort(node.children);
    return list;
  };
  return sort(roots);
}

export function descendantIds(
  units: { id: string; parentUnitId: string | null }[],
  id: string,
): Set<string> {
  const ids = new Set([id]);
  let changed = true;
  while (changed) {
    changed = false;
    for (const unit of units) {
      if (unit.parentUnitId && ids.has(unit.parentUnitId) && !ids.has(unit.id)) {
        ids.add(unit.id);
        changed = true;
      }
    }
  }
  return ids;
}

export function unitPath(
  unitId: string,
  units: { id: string; name: string; parentUnitId: string | null }[],
): string {
  const byId = new Map(units.map((unit) => [unit.id, unit]));
  const names: string[] = [];
  const seen = new Set<string>();
  let current = byId.get(unitId);
  while (current && !seen.has(current.id)) {
    seen.add(current.id);
    names.unshift(current.name);
    current = current.parentUnitId ? byId.get(current.parentUnitId) : undefined;
  }
  return names.join(' / ');
}

export function createsCycle<T extends { id: string }>(
  rows: T[],
  id: string,
  newParentId: string,
  parentOf: (row: T) => string | null,
): boolean {
  if (!newParentId) return false;
  const byId = new Map(rows.map((row) => [row.id, row]));
  const seen = new Set<string>();
  let current: string | null = newParentId;
  while (current) {
    if (current === id) return true;
    if (seen.has(current)) return false;
    seen.add(current);
    const row = byId.get(current);
    if (!row) return false;
    current = parentOf(row);
  }
  return false;
}

export function todayIso(): string {
  return new Date().toISOString().slice(0, 10);
}

/** Keep an existing inactive reference selectable while editing its record. */
export function withCurrentRef(options: OrgRefItem[], id: string, name: string): OrgRefItem[] {
  if (!id || !name || name === '-' || name === '—' || options.some((option) => option.id === id)) {
    return options;
  }
  return [...options, { id, code: '', name }];
}
