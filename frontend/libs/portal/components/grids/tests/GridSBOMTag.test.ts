// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

import {config, mount} from '@vue/test-utils';
import {ref} from 'vue';
import {afterAll, beforeAll, beforeEach, describe, expect, it, vi} from 'vitest';
import {Group} from '@shared/user/models/Rights';
import GridSBOM from '../GridSBOM.vue';

const state = vi.hoisted(() => ({
  project: {
    isDeprecated: false,
    accessRights: {
      groups: [] as string[],
      allowSBOMAction: {upload: true, delete: true},
      allowProjectVersion: {update: true},
    },
  },
  item: {
    _key: 'sbom',
    versionKey: 'version',
    versionName: 'main',
    metaInfo: {name: 'SBOM'},
    approvalInfo: {isInApproval: false},
    uploaded: '2025-01-01T00:00:00Z',
    tag: 'release',
    tagImmutable: true,
  },
}));

vi.mock('@disclosure-portal/stores/project.store', () => ({
  useProjectStore: () => ({currentProject: state.project}),
}));
vi.mock('@disclosure-portal/stores/sbom.store', () => ({
  useSbomStore: () => ({
    getCurrentVersion: {_key: 'version', name: 'main'},
    getChannelSpdxs: [state.item],
    getAllSBOMsFlat: [state.item],
    allVersions: [],
    fetchAllSBOMsFlat: vi.fn().mockResolvedValue(undefined),
  }),
}));
vi.mock('@disclosure-portal/stores/app', () => ({useAppStore: () => ({getLabelsTools: {}})}));
vi.mock('@shared/stores/idle.store', () => ({useIdleStore: () => ({})}));
vi.mock('@shared/stores/language.store', () => ({useLanguageStore: () => ({appLanguage: ref('en')})}));
vi.mock('@shared/composables/useTableActionSlider', () => ({useTableActionSlider: () => ({sliderWidth: ref(100)})}));
vi.mock('@shared/composables/useSnackbar', () => ({default: () => ({info: vi.fn()})}));

const tableStub = {
  props: ['items'],
  template: '<div><slot name="item.tag" :item="items[0]" /></div>',
};
const tooltipStub = {
  props: ['text', 'disabled'],
  template: '<div class="tooltip" :data-disabled="disabled" :data-text="text"><slot /></div>',
};
const dialogStub = {
  template: '<div class="tag-dialog"><slot :showDialog="() => {}" /></div>',
};

function renderGrid() {
  return mount(GridSBOM, {
    global: {
      stubs: {
        TableLayout: {template: '<div><slot name="table" /></div>'},
        'v-data-table': tableStub,
        'v-chip': {template: '<div class="chip"><slot /></div>'},
        'v-icon': true,
        Tooltip: tooltipStub,
        DSpdxTagDialog: dialogStub,
        ReviewRemarkDialog: true,
        ConfirmationDialog: true,
        SbomValidationErrorsDialog: true,
        'v-dialog': true,
      },
    },
  });
}

describe('portal SBOM tag', () => {
  const originalTMock = config.global.mocks.$t;
  beforeAll(() => {
    delete config.global.mocks.$t;
  });
  afterAll(() => {
    config.global.mocks.$t = originalTMock;
  });

  beforeEach(() => {
    state.item.tagImmutable = true;
    state.item.approvalInfo.isInApproval = false;
    state.project.isDeprecated = false;
    state.project.accessRights.groups = [];
    state.project.accessRights.allowSBOMAction.upload = true;
    state.project.accessRights.allowSBOMAction.delete = true;
    state.project.accessRights.allowProjectVersion.update = true;
  });

  it('shows immutable tags without an edit dialog for ordinary users', () => {
    const wrapper = renderGrid();
    expect(wrapper.find('.tag-dialog').exists()).toBe(false);
    expect(wrapper.find('.chip').text()).toContain('release');
    expect(wrapper.find('.tooltip').attributes('data-disabled')).toBe('false');
  });

  it.each([Group.UserDomainAdmin, Group.UserFOSSOffice])('permits %s to edit immutable tags', (role) => {
    state.project.accessRights.groups = [role];
    const wrapper = renderGrid();
    expect(wrapper.find('.tag-dialog').exists()).toBe(true);
    expect(wrapper.find('.tooltip').exists()).toBe(false);
  });

  it('keeps immutable tags read-only if project update permission is missing', () => {
    state.project.accessRights.groups = [Group.UserDomainAdmin];
    state.project.accessRights.allowProjectVersion.update = false;
    const wrapper = renderGrid();
    expect(wrapper.find('.tag-dialog').exists()).toBe(false);
    expect(wrapper.find('.tooltip').attributes('data-disabled')).toBe('true');
  });

  it('keeps existing approval restrictions for privileged users', () => {
    state.project.accessRights.groups = [Group.UserFOSSOffice];
    state.item.approvalInfo.isInApproval = true;
    const wrapper = renderGrid();
    expect(wrapper.find('.tag-dialog').exists()).toBe(false);
    expect(wrapper.find('.tooltip').attributes('data-disabled')).toBe('true');
  });

  it('allows ordinary users to edit mutable tags', () => {
    state.item.tagImmutable = false;
    const wrapper = renderGrid();
    expect(wrapper.find('.tag-dialog').exists()).toBe(true);
    expect(wrapper.find('.tooltip').exists()).toBe(false);
  });
});
