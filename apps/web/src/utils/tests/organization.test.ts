import { describe, expect, it } from 'vitest';
import type { OrgRefItem, OrgUnit } from '../../types/organization';
import { buildUnitTree, createsCycle, descendantIds, unitPath, withCurrentRef } from '../organization';

const units: OrgUnit[] = [
  { id: 'a', parentUnitId: null, unitTypeId: 't', unitTypeName: 'T', code: 'A', name: 'Alpha', description: '', isActive: true, childCount: 1, positionCount: 0 },
  { id: 'b', parentUnitId: null, unitTypeId: 't', unitTypeName: 'T', code: 'B', name: 'Beta', description: '', isActive: true, childCount: 0, positionCount: 0 },
  { id: 'a1', parentUnitId: 'a', unitTypeId: 't', unitTypeName: 'T', code: 'A1', name: 'Anak', description: '', isActive: true, childCount: 0, positionCount: 0 },
];

describe('organization utilities', () => {
  it('builds a name-sorted tree', () => {
    const tree = buildUnitTree(units);
    expect(tree.map((node) => node.name)).toEqual(['Alpha', 'Beta']);
    expect(tree[0]!.children.map((node) => node.name)).toEqual(['Anak']);
  });

  it('returns a unit and all descendants', () => {
    expect([...descendantIds(units, 'a')].sort()).toEqual(['a', 'a1']);
  });

  it('renders a slash-separated unit path', () => {
    expect(unitPath('a1', units)).toBe('Alpha / Anak');
  });

  it('detects a parent cycle', () => {
    expect(createsCycle(units, 'a', 'a1', (unit) => unit.parentUnitId)).toBe(true);
    expect(createsCycle(units, 'a1', 'b', (unit) => unit.parentUnitId)).toBe(false);
  });

  it('keeps an inactive current reference in form options', () => {
    const refs: OrgRefItem[] = [{ id: 'active', code: 'A', name: 'Active' }];
    const withInactive = withCurrentRef(refs, 'inactive', 'Inactive');
    expect(withInactive.map((ref) => ref.id)).toEqual(['active', 'inactive']);
    expect(withCurrentRef(withInactive, 'inactive', 'Inactive')).toBe(withInactive);
    expect(withCurrentRef(refs, '', '')).toBe(refs);
  });
});
