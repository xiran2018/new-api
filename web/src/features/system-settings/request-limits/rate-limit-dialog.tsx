/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

const rateLimitDialogSchema = z.object({
  groupName: z.string().min(1, 'Group name is required'),
  maxRequests: z
    .number()
    .min(0, 'Must be ≥ 0')
    .max(2147483647, 'Must be ≤ 2,147,483,647'),
  maxSuccess: z
    .number()
    .min(1, 'Must be ≥ 1')
    .max(2147483647, 'Must be ≤ 2,147,483,647'),
})

type RateLimitDialogFormValues = z.infer<typeof rateLimitDialogSchema>

const RATE_LIMIT_FORM_ID = 'rate-limit-form'

export type RateLimitEntryData = {
  groupName: string
  maxRequests: number
  maxSuccess: number
}

type RateLimitDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSave: (data: RateLimitEntryData) => void
  editData?: RateLimitEntryData | null
}

function formatGroupLabel(groupName: string, t: (key: string) => string) {
  if (groupName.startsWith('user:')) {
    return `${t('User group')}: ${groupName.slice(5)}`
  }
  if (groupName.startsWith('token:')) {
    return `${t('Token group')}: ${groupName.slice(6)}`
  }
  return `${t('Legacy group')}: ${groupName}`
}

export function RateLimitDialog({
  open,
  onOpenChange,
  onSave,
  editData,
}: RateLimitDialogProps) {
  const { t } = useTranslation()
  const isEditMode = !!editData
  const [groupOptions, setGroupOptions] = useState<{
    user: string[]
    token: string[]
  }>({
    // Render common configured groups immediately while the administrator
    // endpoint is loading. The response replaces these with the exact list.
    user: ['default', 'vip', 'svip'],
    token: ['default', 'vip', 'svip'],
  })

  useEffect(() => {
    if (!open) return
    const loadOptions = async () => {
      try {
        const response = await api.get('/api/group/rate-limit-options')
        const data = response.data?.data ?? {}
        const user = Array.isArray(data.user_groups) ? data.user_groups : []
        const token = Array.isArray(data.token_groups) ? data.token_groups : []
        if (user.length > 0 || token.length > 0) {
          setGroupOptions({ user, token })
          return
        }
      } catch {
        // Fall back to the long-standing group endpoint below.
      }

      try {
        const response = await api.get('/api/group/')
        const groups = Array.isArray(response.data?.data)
          ? response.data.data.filter(
              (group: unknown): group is string => typeof group === 'string'
            )
          : []
        setGroupOptions(
          groups.length > 0
            ? { user: groups, token: groups }
            : {
                user: ['default', 'vip', 'svip'],
                token: ['default', 'vip', 'svip'],
              }
        )
      } catch {
        // Keep a useful selector even while a newly started server is still
        // warming up. Existing JSON entries remain editable separately.
        setGroupOptions({
          user: ['default', 'vip', 'svip'],
          token: ['default', 'vip', 'svip'],
        })
      }
    }
    void loadOptions()
  }, [open])

  const form = useForm<RateLimitDialogFormValues>({
    resolver: zodResolver(rateLimitDialogSchema),
    defaultValues: {
      groupName: '',
      maxRequests: 0,
      maxSuccess: 1,
    },
  })

  useEffect(() => {
    if (editData) {
      form.reset(editData)
    } else {
      form.reset({
        groupName: '',
        maxRequests: 0,
        maxSuccess: 1,
      })
    }
  }, [editData, form, open])

  const handleSubmit = (values: RateLimitDialogFormValues) => {
    onSave(values)
    form.reset()
    onOpenChange(false)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={
        isEditMode ? t('Edit group rate limit') : t('Add group rate limit')
      }
      description={t(
        'Configure rate limiting rules for a specific user group.'
      )}
      contentClassName='sm:max-w-[500px]'
      contentHeight='auto'
      bodyClassName='space-y-4'
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            onClick={() => onOpenChange(false)}
          >
            {t('Cancel')}
          </Button>
          <Button type='submit' form={RATE_LIMIT_FORM_ID}>
            {isEditMode ? t('Update') : t('Add')}
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id={RATE_LIMIT_FORM_ID}
          onSubmit={form.handleSubmit(handleSubmit)}
          className='space-y-4'
        >
          <FormField
            control={form.control}
            name='groupName'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Group Name')}</FormLabel>
                <FormControl>
                  <select
                    value={field.value || ''}
                    onChange={(event) => field.onChange(event.target.value)}
                    disabled={isEditMode}
                    className='border-input bg-background focus-visible:border-ring focus-visible:ring-ring/50 dark:bg-input/30 dark:hover:bg-input/50 h-8 w-full rounded-lg border px-2.5 text-sm outline-none focus-visible:ring-3 disabled:cursor-not-allowed disabled:opacity-50'
                  >
                    <option
                      value=''
                      disabled
                      className='bg-white text-gray-900'
                      style={{ color: '#111827', backgroundColor: '#ffffff' }}
                    >
                      {t('Select a group')}
                    </option>
                    {groupOptions.user.length > 0 && (
                      <optgroup
                        label={t('User groups')}
                        className='bg-white text-gray-900'
                        style={{ color: '#111827', backgroundColor: '#ffffff' }}
                      >
                        {groupOptions.user.map((name) => (
                          <option
                            key={`user:${name}`}
                            value={`user:${name}`}
                            className='bg-white text-gray-900'
                            style={{
                              color: '#111827',
                              backgroundColor: '#ffffff',
                            }}
                          >
                            {formatGroupLabel(`user:${name}`, t)}
                          </option>
                        ))}
                      </optgroup>
                    )}
                    {groupOptions.token.length > 0 && (
                      <optgroup
                        label={t('Token groups')}
                        className='bg-white text-gray-900'
                        style={{ color: '#111827', backgroundColor: '#ffffff' }}
                      >
                        {groupOptions.token.map((name) => (
                          <option
                            key={`token:${name}`}
                            value={`token:${name}`}
                            className='bg-white text-gray-900'
                            style={{
                              color: '#111827',
                              backgroundColor: '#ffffff',
                            }}
                          >
                            {formatGroupLabel(`token:${name}`, t)}
                          </option>
                        ))}
                      </optgroup>
                    )}
                    {editData &&
                      ![
                        ...groupOptions.user.map((name) => `user:${name}`),
                        ...groupOptions.token.map((name) => `token:${name}`),
                      ].includes(editData.groupName) && (
                        <optgroup
                          label={t('Legacy configuration')}
                          className='bg-white text-gray-900'
                          style={{
                            color: '#111827',
                            backgroundColor: '#ffffff',
                          }}
                        >
                          <option
                            value={editData.groupName}
                            className='bg-white text-gray-900'
                            style={{
                              color: '#111827',
                              backgroundColor: '#ffffff',
                            }}
                          >
                            {formatGroupLabel(editData.groupName, t)}
                          </option>
                        </optgroup>
                      )}
                  </select>
                </FormControl>
                <FormDescription>
                  {isEditMode
                    ? t('Group selection cannot be changed when editing.')
                    : t(
                        'Select whether this is a user group or a token group.'
                      )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name='maxRequests'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Max Requests (including failures)')}</FormLabel>
                <FormControl>
                  <div className='flex items-center gap-2'>
                    <Input
                      type='number'
                      min={0}
                      max={2147483647}
                      step={1}
                      {...field}
                      onChange={(e) =>
                        field.onChange(parseInt(e.target.value) || 0)
                      }
                    />
                    <span className='text-muted-foreground text-sm'>
                      {t('times')}
                    </span>
                  </div>
                </FormControl>
                <FormDescription>
                  {t('Total requests allowed per period. 0 = unlimited.')}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name='maxSuccess'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Max Successful Requests')}</FormLabel>
                <FormControl>
                  <div className='flex items-center gap-2'>
                    <Input
                      type='number'
                      min={1}
                      max={2147483647}
                      step={1}
                      {...field}
                      onChange={(e) =>
                        field.onChange(parseInt(e.target.value) || 1)
                      }
                    />
                    <span className='text-muted-foreground text-sm'>
                      {t('times')}
                    </span>
                  </div>
                </FormControl>
                <FormDescription>
                  {t('Only successful requests count toward this limit.')}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        </form>
      </Form>
    </Dialog>
  )
}
