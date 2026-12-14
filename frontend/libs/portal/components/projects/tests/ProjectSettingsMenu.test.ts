// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

import {config, mount} from '@vue/test-utils';
import {beforeEach, describe, expect, it, vi} from 'vitest';
import {reactive} from 'vue';
import ProjectSettingsMenu from '../ProjectSettingsMenu.vue';

if (config.global.mocks && '$t' in config.global.mocks) {
  delete config.global.mocks.$t;
}

const {projectStore, wizardStore} = vi.hoisted(() => ({
  projectStore: {currentProject: undefined as any},
  wizardStore: {openWizard: vi.fn()},
}));

vi.mock('@disclosure-portal/stores/project.store', () => ({useProjectStore: () => projectStore}));
vi.mock('@disclosure-portal/stores/wizard.store', () => ({useWizardStore: () => wizardStore}));

const MenuItemStub = {
  props: ['text'],
  emits: ['click'],
  template: '<button class="menu-item" @click="$emit(\'click\')">{{ text }}</button>',
};

const mountMenu = () =>
  mount(ProjectSettingsMenu, {
    global: {
      stubs: {
        'v-btn': {template: '<button><slot /></button>'},
        'v-icon': true,
        'v-menu': {template: '<div><slot /></div>'},
        'v-list': {template: '<div><slot /></div>'},
        Tooltip: true,
        ProjectSettings: true,
        MenuItem: MenuItemStub,
      },
    },
  });

const itemTexts = (wrapper: ReturnType<typeof mountMenu>) => wrapper.findAll('.menu-item').map((i) => i.text());

describe('ProjectSettingsMenu', () => {
  beforeEach(() => {
    wizardStore.openWizard.mockClear();
    projectStore.currentProject = reactive({
      allowProjectEdit: true,
      isProjectOwner: true,
      isGroup: false,
      showSubscriptionButton: true,
      hasSubscriptions: false,
    });
  });

  it('lists settings, wizard and subscriptions', () => {
    expect(itemTexts(mountMenu())).toEqual(['Edit settings', 'Open Wizard', 'Subscriptions']);
  });

  it('hides wizard for groups', () => {
    projectStore.currentProject.isGroup = true;
    expect(itemTexts(mountMenu())).toEqual(['Edit settings', 'Subscriptions']);
  });

  it('renders no menu when no entry is available', () => {
    Object.assign(projectStore.currentProject, {
      allowProjectEdit: false,
      isProjectOwner: false,
      showSubscriptionButton: false,
    });
    expect(mountMenu().find('button').exists()).toBe(false);
  });

  it('opens wizard in edit mode and emits subscription event', async () => {
    const wrapper = mountMenu();
    const items = wrapper.findAll('.menu-item');
    await items[1].trigger('click');
    expect(wizardStore.openWizard).toHaveBeenCalledWith({project: projectStore.currentProject, mode: 'edit'});
    await items[2].trigger('click');
    expect(wrapper.emitted('openSubscriptions')).toHaveLength(1);
  });
});
