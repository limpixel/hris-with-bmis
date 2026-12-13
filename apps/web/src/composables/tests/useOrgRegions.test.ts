import { describe, expect, it } from 'vitest';
import { useOrgRegions } from '../useOrgRegions';

describe('useOrgRegions', () => {
  it('cascades province to city to district to village', () => {
    const regions = useOrgRegions();
    regions.selectProvince('prov-jabar');
    expect(regions.cities.value.map((city) => city.name)).toEqual(['Kota Bandung', 'Kota Bekasi']);

    regions.selectCity('city-bandung');
    expect(regions.districts.value.map((district) => district.name)).toEqual(['Coblong', 'Cicendo']);

    regions.selectDistrict('dist-coblong');
    expect(regions.villages.value.map((village) => village.name)).toEqual(['Dago', 'Lebak Siliwangi']);
  });

  it('clears child options when a parent changes', () => {
    const regions = useOrgRegions();
    regions.selectProvince('prov-jabar');
    regions.selectCity('city-bandung');
    regions.selectDistrict('dist-coblong');
    regions.selectProvince('prov-dki');
    expect(regions.districts.value).toEqual([]);
    expect(regions.villages.value).toEqual([]);
    expect(regions.cities.value.map((city) => city.name)).toEqual(['Kota Jakarta Selatan', 'Kota Jakarta Pusat']);
  });

  it('loads an existing chain at once', () => {
    const regions = useOrgRegions();
    regions.loadChain('prov-dki', 'city-jaksel', 'dist-setiabudi');
    expect(regions.cities.value).toHaveLength(2);
    expect(regions.districts.value).toHaveLength(2);
    expect(regions.villages.value.map((village) => village.postalCode)).toEqual(['12910', '12940']);
  });
});
