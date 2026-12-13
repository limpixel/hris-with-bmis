import { beforeEach, describe, expect, it } from 'vitest';
import { createLocalRepository } from '../repository';

type Row = { id: string; name: string };

const key = 'bmis_test_repository_shape_v1';
const repository = createLocalRepository<Row>({ key, seed: [], idOf: (row) => row.id });

describe('local repository corrupt storage', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it.each(['{}', 'null', '123', '"x"'])('rejects non-array JSON: %s', async (raw) => {
    localStorage.setItem(key, raw);
    await expect(repository.list()).rejects.toThrow('CORRUPT');
  });
});
