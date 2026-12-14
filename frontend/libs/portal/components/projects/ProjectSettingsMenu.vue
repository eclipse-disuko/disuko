<!-- SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG -->
<!---->
<!-- SPDX-License-Identifier: Apache-2.0 -->

<script setup lang="ts">
import type {Project} from '@disclosure-portal/model/Project';
import {useProjectStore} from '@disclosure-portal/stores/project.store';
import {useWizardStore} from '@disclosure-portal/stores/wizard.store';
import {computed, ref} from 'vue';
import {useI18n} from 'vue-i18n';

const emit = defineEmits<{
  openSubscriptions: [];
}>();

const {t} = useI18n();
const projectStore = useProjectStore();
const wizardStore = useWizardStore();

const currentProject = computed((): Project => projectStore.currentProject!);
const projectSettings = ref();

const showSettings = computed(() => currentProject.value.allowProjectEdit);
const showWizard = computed(() => currentProject.value.isProjectOwner && !currentProject.value.isGroup);
const showSubscriptions = computed(() => currentProject.value.showSubscriptionButton);
const showMenu = computed(() => showSettings.value || showWizard.value || showSubscriptions.value);

const openSettings = () => projectSettings.value?.showDialog();
const openWizard = () => wizardStore.openWizard({project: currentProject.value, mode: 'edit'});
</script>

<template>
  <template v-if="showMenu">
    <v-btn
      id="projectSettingsMenu"
      class="text-none"
      min-width="100px"
      variant="tonal"
      color="primary"
      data-testid="projects-settings-menu-button">
      <v-icon size="large">mdi-menu-down</v-icon>
      <span class="font-bold">{{ t('BTN_SETTINGS') }}</span>
    </v-btn>
    <v-menu activator="#projectSettingsMenu">
      <v-list>
        <MenuItem
          v-if="showSettings"
          icon="mdi-cog"
          :text="t('Btn_edit_settings')"
          :tooltip="t('TT_settings_project')"
          data-testid="projects-edit-button"
          @click="openSettings"></MenuItem>
        <MenuItem
          v-if="showWizard"
          icon="mdi-checkbox-marked-circle-plus-outline"
          :text="t('BTN_OPEN_PROJECT_WIZARD')"
          :tooltip="t('TT_OPEN_PROJECT_WIZARD')"
          @click="openWizard"></MenuItem>
        <MenuItem
          v-if="showSubscriptions"
          :icon="currentProject.hasSubscriptions ? 'mdi-bell-ring' : 'mdi-bell'"
          :text="t('BTN_SUBSCRIPTIONS')"
          :tooltip="t('TT_PROJECT_SUBSCRIPTIONS')"
          @click="emit('openSubscriptions')"></MenuItem>
      </v-list>
    </v-menu>
  </template>
  <ProjectSettings v-if="showSettings" ref="projectSettings"></ProjectSettings>
</template>
