import { describe, expect, it } from 'vitest';
import {
  defaultCities,
  defaultDistricts,
  defaultOrgOffices,
  defaultOrgOfficeTypes,
  defaultOrgPositions,
  defaultOrgPositionTypes,
  defaultOrgUnits,
  defaultOrgUnitTypes,
  defaultProvinces,
  defaultVillages,
} from '../organizationSeed';

describe('organization seed', () => {
  it('resolves every unit foreign key', () => {
    const unitIds = new Set(defaultOrgUnits.map((unit) => unit.id));
    const typeIds = new Set(defaultOrgUnitTypes.map((type) => type.id));
    for (const unit of defaultOrgUnits) {
      expect(typeIds.has(unit.unitTypeId)).toBe(true);
      if (unit.parentUnitId) expect(unitIds.has(unit.parentUnitId)).toBe(true);
    }
  });

  it('resolves every position foreign key', () => {
    const unitIds = new Set(defaultOrgUnits.map((unit) => unit.id));
    const typeIds = new Set(defaultOrgPositionTypes.map((type) => type.id));
    const positionIds = new Set(defaultOrgPositions.map((position) => position.id));
    for (const position of defaultOrgPositions) {
      expect(unitIds.has(position.organizationUnitId)).toBe(true);
      expect(typeIds.has(position.positionTypeId)).toBe(true);
      if (position.parentPositionId) expect(positionIds.has(position.parentPositionId)).toBe(true);
    }
  });

  it('resolves every office region', () => {
    const officeTypeIds = new Set(defaultOrgOfficeTypes.map((type) => type.id));
    const provinceIds = new Set(defaultProvinces.map((province) => province.id));
    const cityById = new Map(defaultCities.map((city) => [city.id, city]));
    const districtById = new Map(defaultDistricts.map((district) => [district.id, district]));
    const villageById = new Map(defaultVillages.map((village) => [village.id, village]));

    for (const office of defaultOrgOffices) {
      expect(officeTypeIds.has(office.officeTypeId)).toBe(true);
      expect(provinceIds.has(office.provinceId)).toBe(true);
      expect(cityById.get(office.cityId)?.provinceId).toBe(office.provinceId);
      expect(districtById.get(office.districtId)?.cityId).toBe(office.cityId);
      expect(villageById.get(office.villageId)?.districtId).toBe(office.districtId);
    }
  });

  it('keeps codes unique per table', () => {
    const codes = (rows: { code: string }[]) => rows.map((row) => row.code.toLowerCase());
    expect(new Set(codes(defaultOrgUnits)).size).toBe(defaultOrgUnits.length);
    expect(new Set(codes(defaultOrgPositions)).size).toBe(defaultOrgPositions.length);
    expect(new Set(codes(defaultOrgOffices)).size).toBe(defaultOrgOffices.length);
  });
});
