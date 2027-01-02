/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

export enum WidgetV2HostEventType {
  ConfirmDraft = 'RAGFLOW_WIDGET_CONFIRM_DRAFT',
  ConfirmDraftResult = 'RAGFLOW_WIDGET_CONFIRM_DRAFT_RESULT',
  HostContext = 'DEMEPRO_WIDGET_HOST_CONTEXT',
}

export enum DraftConfirmStatus {
  Idle = 'idle',
  Confirming = 'confirming',
  Confirmed = 'confirmed',
  Declined = 'declined',
  Error = 'error',
}

export enum WidgetMediaKind {
  Image = 'image',
  Video = 'video',
}

export enum ToolNarrationState {
  Running = 'running',
  Completed = 'completed',
  Error = 'error',
}

export interface HostPageContext {
  pathname: string;
  moduleKey: string;
  pageTitle: string;
}

export interface DraftDetailEntry {
  key: string;
  value: string;
}

export interface DraftCardItem {
  draftId: string;
  title: string;
  toolName?: string;
  summary?: string;
  regcode?: string;
  status?: string;
  expiresAt?: string;
  details: DraftDetailEntry[];
}

export interface DraftConfirmState {
  status: DraftConfirmStatus;
  requestId?: string;
  message?: string;
  errorCode?: string;
  httpStatus?: number;
}

export interface DraftConfirmResponsePayload {
  type: WidgetV2HostEventType.ConfirmDraftResult;
  requestId?: string;
  draftId?: string;
  ok?: boolean;
  status?: number;
  errorCode?: string;
  message?: string;
  data?: unknown;
}

export interface GalleryImageItem {
  src: string;
  alt: string;
  isAtlas: boolean;
  isInternalChunk?: boolean;
  imageId?: string;
  documentId?: string;
}

export interface VideoCardItem {
  src: string;
  title: string;
  mimeType: string;
  isAtlas: boolean;
}

export interface ToolNarrationStep {
  id: string;
  label: string;
  toolName?: string;
  state: ToolNarrationState;
  elapsedMs?: number;
}

export interface WidgetThemeConfig {
  mode: string;
  enableStreaming: boolean;
  isMuted: boolean;
  widgetVersion: string | null;
  widgetV1: string | null;
  widgetTitle?: string;
  widgetSubtitle?: string;
  widgetFooter?: string;
  widgetFooterLink?: string;
  widgetAccentColor: string;
  widgetAccentColorStrong: string;
  widgetBackgroundColor: string;
  widgetTextColor: string;
  widgetHeaderTextColor: string;
  widgetFooterTextColor: string;
}

export interface AttachedUploadItem {
  id: string;
  file: File;
  name: string;
  isImage: boolean;
  previewUrl?: string;
  progress: number;
  uploading: boolean;
  error?: string;
}
