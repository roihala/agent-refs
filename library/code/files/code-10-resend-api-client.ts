// Source: resend/resend-node — src/resend.ts  (excerpt: lines 1-2, 21, 31-257 of 325; resource-class imports and get/put/patch/delete omitted)
// Permalink: https://github.com/resend/resend-node/blob/3ee859735f5adfa3e02bad6313fbd49e68d55862/src/resend.ts
// License: MIT (c) Resend.

import { version } from '../package.json';
import { ApiKeys } from './api-keys/api-keys';
import type { ErrorResponse, Response } from './interfaces';
// [... resource-class imports elided ...]

const defaultBaseUrl = 'https://api.resend.com';
const defaultUserAgent = `resend-node:${version}`;

function getDefaultBaseUrl(): string {
  return typeof process !== 'undefined' && process.env
    ? process.env.RESEND_BASE_URL || defaultBaseUrl
    : defaultBaseUrl;
}

function getDefaultUserAgent(): string {
  return typeof process !== 'undefined' && process.env
    ? process.env.RESEND_USER_AGENT || defaultUserAgent
    : defaultUserAgent;
}

function isDebugEnabled(): boolean {
  return typeof process !== 'undefined' && process.env
    ? process.env.RESEND_DEBUG === 'true'
    : false;
}

export interface ResendOptions {
  baseUrl?: string;
  userAgent?: string;
}

export class Resend {
  readonly baseUrl: string;
  readonly userAgent: string;
  private readonly debug: boolean;
  private readonly headers: Headers;

  readonly segments = new Segments(this);
  readonly apiKeys = new ApiKeys(this);
  /**
   * @deprecated Use segments instead
   */
  readonly audiences = this.segments;
  readonly automations = new Automations(this);
  readonly batch = new Batch(this);
  readonly broadcasts = new Broadcasts(this);
  readonly contactProperties = new ContactProperties(this);
  readonly contacts = new Contacts(this);
  readonly domains = new Domains(this);
  readonly emails = new Emails(this);
  readonly events = new Events(this);
  readonly inboxes = new Inboxes(this);
  readonly logs = new Logs(this);
  readonly oauthGrants = new OAuthGrants(this);
  readonly suppressions = new Suppressions(this);
  readonly templates = new Templates(this);
  readonly topics = new Topics(this);
  readonly usage = new Usage(this);
  readonly webhooks = new Webhooks(this);

  constructor(
    readonly key?: string,
    options?: ResendOptions,
  ) {
    if (!key) {
      if (typeof process !== 'undefined' && process.env) {
        this.key = process.env.RESEND_API_KEY;
      }

      if (!this.key) {
        throw new Error(
          'Missing API key. Pass it to the constructor `new Resend("re_123")`',
        );
      }
    }

    this.baseUrl = options?.baseUrl ?? getDefaultBaseUrl();
    this.userAgent = options?.userAgent ?? getDefaultUserAgent();
    this.debug = isDebugEnabled();

    this.headers = new Headers({
      Authorization: `Bearer ${this.key}`,
      'User-Agent': this.userAgent,
      'Content-Type': 'application/json',
    });
  }

  private logError(error: ErrorResponse, path: string, status?: number): void {
    if (!this.debug) {
      return;
    }

    console.error('[Resend API Error]:', {
      ...(status !== undefined && { status }),
      error,
      path,
    });
  }

  async fetchRequest<T>(path: string, options = {}): Promise<Response<T>> {
    if (hasDotSegment(path)) {
      return {
        data: null,
        error: {
          message: 'Path parameters cannot be `.` or `..`.',
          statusCode: null,
          name: 'invalid_parameter',
        },
        headers: null,
      };
    }

    const { signal } = options as RequestInit;

    try {
      const response = await fetch(`${this.baseUrl}${path}`, options);

      if (!response.ok) {
        try {
          const rawError = await response.text();
          const parsedError = JSON.parse(rawError);

          this.logError(parsedError, path, response.status);

          return {
            data: null,
            error: parsedError,
            headers: Object.fromEntries(response.headers.entries()),
          };
        } catch (err) {
          if (signal?.aborted && err === signal.reason) {
            throw err;
          }

          if (err instanceof SyntaxError) {
            const error: ErrorResponse = {
              name: 'application_error',
              statusCode: response.status,
              message:
                'Internal server error. We are unable to process your request right now, please try again later.',
            };

            this.logError(error, path, response.status);

            return {
              data: null,
              error,
              headers: Object.fromEntries(response.headers.entries()),
            };
          }

          const error: ErrorResponse = {
            message: response.statusText,
            statusCode: response.status,
            name: 'application_error',
          };

          if (err instanceof Error) {
            const errorWithMessage = { ...error, message: err.message };

            this.logError(errorWithMessage, path, response.status);

            return {
              data: null,
              error: errorWithMessage,
              headers: Object.fromEntries(response.headers.entries()),
            };
          }

          this.logError(error, path, response.status);

          return {
            data: null,
            error,
            headers: Object.fromEntries(response.headers.entries()),
          };
        }
      }

      const data = await response.json();
      return {
        data,
        error: null,
        headers: Object.fromEntries(response.headers.entries()),
      };
    } catch {
      const error: ErrorResponse = {
        name: 'application_error',
        statusCode: null,
        message: 'Unable to fetch data. The request could not be resolved.',
      };

      this.logError(error, path);

      return {
        data: null,
        error,
        headers: null,
      };
    }
  }

  async post<T>(
    path: string,
    entity?: unknown,
    options: PostOptions & IdempotentRequest = {},
  ) {
    const headers = new Headers(this.headers);
    const isFormData =
      typeof FormData !== 'undefined' && entity instanceof FormData;

    if (isFormData) {
      headers.delete('Content-Type');
    }

    if (options.headers) {
      for (const [key, value] of new Headers(options.headers).entries()) {
        headers.set(key, value);
      }
    }
    if (options.idempotencyKey) {
      headers.set('Idempotency-Key', options.idempotencyKey);
    }
    const requestOptions = {
      method: 'POST',
      body: isFormData ? entity : JSON.stringify(entity),
      ...options,
      headers,
    };

    return this.fetchRequest<T>(path, requestOptions);
  }

  // [... get / put / patch / delete follow the same shape as post ...]
}
