import { ref } from 'vue';
import { defaultCities, defaultDistricts, defaultVillages } from '../data/organizationSeed';
import type { CityRef, DistrictRef, VillageRef } from '../types/organization';

export function useOrgRegions() {
  const cities = ref<CityRef[]>([]);
  const districts = ref<DistrictRef[]>([]);
  const villages = ref<VillageRef[]>([]);

  const fillCities = (provinceId: string): void => {
    cities.value = defaultCities.filter((city) => city.provinceId === provinceId);
  };
  const fillDistricts = (cityId: string): void => {
    districts.value = defaultDistricts.filter((district) => district.cityId === cityId);
  };
  const fillVillages = (districtId: string): void => {
    villages.value = defaultVillages.filter((village) => village.districtId === districtId);
  };

  const selectProvince = (id: string): void => {
    fillCities(id);
    districts.value = [];
    villages.value = [];
  };

  const selectCity = (id: string): void => {
    fillDistricts(id);
    villages.value = [];
  };

  const selectDistrict = (id: string): void => {
    fillVillages(id);
  };

  const loadChain = (provinceId: string, cityId: string, districtId: string): void => {
    fillCities(provinceId);
    fillDistricts(cityId);
    fillVillages(districtId);
  };

  return { cities, districts, villages, selectProvince, selectCity, selectDistrict, loadChain };
}
