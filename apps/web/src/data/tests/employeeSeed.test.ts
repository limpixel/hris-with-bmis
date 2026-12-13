import { describe, expect, it } from 'vitest';
import {
  defaultCities,
  defaultDistricts,
  defaultOrgOffices,
  defaultOrgPositions,
  defaultProvinces,
  defaultVillages,
} from '../organizationSeed';
import {
  defaultEmployeeAssignments,
  defaultEmployees,
  defaultPeople,
} from '../employeeSeed';
import { todayIso } from '../../utils/organization';

const current = (validFrom: string, validTo: string): boolean => {
  const today = todayIso();
  return (!validFrom || validFrom <= today) && (!validTo || validTo >= today);
};

describe('employee seed', () => {
  it('seeds twelve unique employees and six linked demo accounts', () => {
    expect(defaultEmployees).toHaveLength(12);
    expect(new Set(defaultEmployees.map((employee) => employee.id)).size).toBe(12);
    expect(new Set(defaultEmployees.map((employee) => employee.employeeNumber)).size).toBe(12);

    const linked = defaultEmployees.filter((employee) => employee.accountUserId);
    expect(linked).toHaveLength(6);
    expect(new Set(linked.map((employee) => employee.accountUserId)).size).toBe(6);
    expect(linked.map((employee) => employee.accountUserId).sort()).toEqual([
      'usr-admin-1',
      'usr-employee-asep',
      'usr-employee-budi',
      'usr-user-1',
      'usr-user-2',
      'usr-user-3',
    ]);
  });

  it('seeds fifteen assignment rows that all reference real organisation records', () => {
    expect(defaultEmployeeAssignments).toHaveLength(15);

    const employeeIds = new Set(defaultEmployees.map((employee) => employee.id));
    const positionIds = new Set(defaultOrgPositions.map((position) => position.id));
    const officeIds = new Set(defaultOrgOffices.map((office) => office.id));

    for (const assignment of defaultEmployeeAssignments) {
      expect(employeeIds.has(assignment.employeeId)).toBe(true);
      expect(positionIds.has(assignment.positionId)).toBe(true);
      expect(officeIds.has(assignment.officeId)).toBe(true);
    }
  });

  it('keeps every person address chain valid', () => {
    for (const person of defaultPeople) {
      const province = defaultProvinces.find((row) => row.id === person.provinceId);
      const city = defaultCities.find((row) => row.id === person.cityId);
      const district = defaultDistricts.find((row) => row.id === person.districtId);
      const village = defaultVillages.find((row) => row.id === person.villageId);

      expect(province, `${person.fullName} province`).toBeDefined();
      expect(city, `${person.fullName} city`).toBeDefined();
      expect(city?.provinceId).toBe(person.provinceId);
      expect(district, `${person.fullName} district`).toBeDefined();
      expect(district?.cityId).toBe(person.cityId);
      expect(village, `${person.fullName} village`).toBeDefined();
      expect(village?.districtId).toBe(person.districtId);
    }
  });

  it('gives every employee at least one placement and leaves Rizky terminated at the end of 2025', () => {
    for (const employee of defaultEmployees) {
      expect(
        defaultEmployeeAssignments.some((assignment) => assignment.employeeId === employee.id),
      ).toBe(true);
    }

    const rizky = defaultEmployeeAssignments
      .filter((assignment) => assignment.employeeId === 'emp-rizky')
      .sort((a, b) => b.validFrom.localeCompare(a.validFrom))[0];
    expect(rizky?.validTo).toBe('2025-12-31');
  });

  it('keeps the two empty Plan 1 positions unassigned', () => {
    for (const positionId of ['pos-recruiter', 'pos-marketing']) {
      expect(
        defaultEmployeeAssignments.some((assignment) => assignment.positionId === positionId),
      ).toBe(false);
    }
  });

  it('models the current holder counts needed by organisation pages', () => {
    const currentHolders = (positionId: string): Set<string> =>
      new Set(
        defaultEmployeeAssignments
          .filter(
            (assignment) =>
              assignment.positionId === positionId && current(assignment.validFrom, assignment.validTo),
          )
          .map((assignment) => assignment.employeeId),
      );

    expect(currentHolders('pos-hr-head').size).toBe(1);
    expect(currentHolders('pos-frontend').size).toBe(2);
    expect(defaultOrgPositions.find((position) => position.id === 'pos-hr-head')?.allowsMultipleHolders).toBe(
      false,
    );
  });
});
