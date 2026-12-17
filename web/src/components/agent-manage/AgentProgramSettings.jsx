/*
Copyright (C) 2025 QuantumNous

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

import React, { useEffect, useState } from 'react';
import {
  Banner,
  Button,
  Card,
  Input,
  InputNumber,
  Spin,
  TextArea,
  Typography,
} from '@douyinfe/semi-ui';
import { Plus, Trash2 } from 'lucide-react';
import { API, showError, showSuccess } from '../../helpers';
import { discountLabel } from '../agent/AgentProgram';

const { Text } = Typography;
const MIN_DISCOUNT = 0.6;

// 管理员：代理政策设置（建站服务费、缴费说明、进货折扣档位）
const AgentProgramSettings = ({ t }) => {
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [fee, setFee] = useState(1098);
  const [notice, setNotice] = useState('');
  const [tiers, setTiers] = useState([]);
  const [qrcode, setQrcode] = useState('');
  const [contactTip, setContactTip] = useState('');
  const [original, setOriginal] = useState({});

  const load = async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/option/');
      const { success, message, data } = res.data;
      if (!success) {
        showError(message);
        return;
      }
      const map = {};
      (data || []).forEach((o) => (map[o.key] = o.value));
      const f = parseFloat(map.AgentFeeAmount ?? '1098');
      const n = map.AgentPaymentNotice ?? '';
      let list = [];
      try {
        list = JSON.parse(map.AgentPurchaseTiers || '[]');
      } catch (e) {
        list = [];
      }
      setFee(Number.isFinite(f) ? f : 0);
      setNotice(n);
      setTiers(list);
      setQrcode(map.AgentContactQrcode ?? '');
      setContactTip(map.AgentContactTip ?? '');
      setOriginal({
        AgentContactQrcode: map.AgentContactQrcode ?? '',
        AgentContactTip: map.AgentContactTip ?? '',
        AgentFeeAmount: String(Number.isFinite(f) ? f : 0),
        AgentPaymentNotice: n,
        AgentPurchaseTiers: JSON.stringify(list),
      });
    } catch (e) {
      showError(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const updateTier = (i, field, v) => {
    setTiers((list) =>
      list.map((x, j) => (j === i ? { ...x, [field]: Number(v) || 0 } : x)),
    );
  };

  const validate = () => {
    if (tiers.length === 0) return t('进货档位至少需要一档');
    const sorted = [...tiers].sort((a, b) => a.min_amount - b.min_amount);
    for (let i = 0; i < sorted.length; i++) {
      const x = sorted[i];
      if (!(x.min_amount > 0)) return t('进货金额必须大于 0');
      if (!(x.discount >= MIN_DISCOUNT && x.discount <= 1))
        return t('折扣必须在 0.6 到 1 之间（0.6 表示 6 折）');
      if (i > 0 && x.min_amount === sorted[i - 1].min_amount)
        return t('进货金额不能重复');
      if (i > 0 && x.discount > sorted[i - 1].discount)
        return t('进货金额越高，折扣应越低');
    }
    return '';
  };

  const save = async () => {
    const err = validate();
    if (err) {
      showError(err);
      return;
    }
    const sorted = [...tiers]
      .sort((a, b) => a.min_amount - b.min_amount)
      .map((x) => ({ min_amount: x.min_amount, discount: x.discount }));
    const next = {
      AgentFeeAmount: String(fee || 0),
      AgentPaymentNotice: notice || '',
      AgentPurchaseTiers: JSON.stringify(sorted),
      AgentContactQrcode: (qrcode || '').trim(),
      AgentContactTip: contactTip || '',
    };
    const changed = Object.keys(next).filter((k) => next[k] !== original[k]);
    if (changed.length === 0) {
      showSuccess(t('没有改动'));
      return;
    }
    setSaving(true);
    try {
      for (const key of changed) {
        const res = await API.put('/api/option/', { key, value: next[key] });
        if (!res.data.success) {
          showError(res.data.message);
          return;
        }
      }
      showSuccess(t('保存成功'));
      await load();
    } catch (e) {
      showError(e.message);
    } finally {
      setSaving(false);
    }
  };

  // 选择本地图片，转成 data URL 存进设置（不依赖图床）
  const pickQrcode = (e) => {
    const file = e.target.files && e.target.files[0];
    e.target.value = '';
    if (!file) return;
    if (!/^image\/(png|jpe?g|gif|webp)$/.test(file.type)) {
      showError(t('二维码图片只支持 png、jpg、gif、webp 格式'));
      return;
    }
    if (file.size > 300 * 1024) {
      showError(t('二维码图片太大，请压缩到 300KB 以内'));
      return;
    }
    const reader = new FileReader();
    reader.onload = () => setQrcode(String(reader.result || ''));
    reader.onerror = () => showError(t('读取图片失败'));
    reader.readAsDataURL(file);
  };

  if (loading) {
    return (
      <div className='py-10 flex justify-center'>
        <Spin />
      </div>
    );
  }

  return (
    <div className='py-2 space-y-3 max-w-3xl'>
      <Card className='!rounded-xl' title={t('建站服务费')}>
        <div className='flex items-center gap-2'>
          <InputNumber
            value={fee}
            onChange={(v) => setFee(Number(v) || 0)}
            min={0}
            precision={2}
            prefix='¥'
            style={{ width: 200 }}
          />
          <Text type='tertiary' className='text-xs'>
            {t(
              '展示在“成为代理”页面；开通代理时默认按这个金额记录实收建站费。不含进货额度。',
            )}
          </Text>
        </div>
      </Card>

      <Card className='!rounded-xl' title={t('缴费方式说明')}>
        <TextArea
          value={notice}
          onChange={setNotice}
          maxCount={2000}
          autosize={{ minRows: 3, maxRows: 8 }}
          placeholder={t(
            '例如：添加客服微信 xxx 缴费，备注你的用户名；或填写第三方店铺购买链接',
          )}
        />
        <Text type='tertiary' className='text-xs'>
          {t('展示在“成为代理”和代理“进货”页面。')}
        </Text>
      </Card>

      <Card className='!rounded-xl' title={t('联系客服二维码')}>
        <div className='flex gap-4 flex-wrap items-start'>
          <div
            className='w-36 h-36 rounded-xl flex items-center justify-center overflow-hidden shrink-0'
            style={{
              border: '1px dashed var(--semi-color-border)',
              background: 'var(--semi-color-fill-0)',
            }}
          >
            {qrcode ? (
              <img
                src={qrcode}
                alt='qrcode'
                className='w-full h-full object-contain'
              />
            ) : (
              <Text type='tertiary' className='text-xs'>
                {t('未设置')}
              </Text>
            )}
          </div>
          <div className='flex-1 min-w-[240px] space-y-2'>
            <div className='flex gap-2 flex-wrap'>
              <Button
                onClick={() =>
                  document.getElementById('agent-qrcode-file').click()
                }
              >
                {t('上传二维码图片')}
              </Button>
              {qrcode && (
                <Button type='danger' onClick={() => setQrcode('')}>
                  {t('清除')}
                </Button>
              )}
              <input
                id='agent-qrcode-file'
                type='file'
                accept='image/png,image/jpeg,image/gif,image/webp'
                style={{ display: 'none' }}
                onChange={pickQrcode}
              />
            </div>
            <Input
              value={qrcode.startsWith('data:') ? '' : qrcode}
              onChange={setQrcode}
              disabled={qrcode.startsWith('data:')}
              placeholder={
                qrcode.startsWith('data:')
                  ? t('已上传图片')
                  : t('或填写图片地址，如 https://...png')
              }
            />
            <Input
              value={contactTip}
              onChange={setContactTip}
              maxLength={200}
              placeholder={t(
                '二维码下方提示文字，如：扫码添加客服微信，备注“代理”',
              )}
            />
            <Text type='tertiary' className='text-xs block'>
              {t(
                '设置后，“成为代理”缴费说明和代理“进货”页面会出现“联系客服”按钮，点击弹出这个二维码；不设置则不显示按钮。图片不超过 300KB。',
              )}
            </Text>
          </div>
        </div>
      </Card>

      <Card className='!rounded-xl' title={t('进货折扣档位（按单笔进货金额）')}>
        <Banner
          type='info'
          closeIcon={null}
          className='!mb-3'
          description={t(
            '单笔进货金额达到某一档即享受该档折扣，低于最低一档不能进货。折扣最低 0.6（6 折），金额越高折扣应越低。到账额度 = 进货金额 ÷ 充值价格 ÷ 折扣。',
          )}
        />
        <div className='space-y-2'>
          {tiers.map((tier, i) => (
            <div key={i} className='flex items-center gap-2 flex-wrap'>
              <span className='text-sm'>{t('单笔满')}</span>
              <InputNumber
                value={tier.min_amount}
                onChange={(v) => updateTier(i, 'min_amount', v)}
                min={0}
                precision={2}
                prefix='¥'
                style={{ width: 160 }}
              />
              <span className='text-sm'>{t('折扣')}</span>
              <InputNumber
                value={tier.discount}
                onChange={(v) => updateTier(i, 'discount', v)}
                min={MIN_DISCOUNT}
                max={1}
                step={0.05}
                precision={2}
                style={{ width: 120 }}
              />
              <Text type='tertiary' className='text-sm w-16'>
                {discountLabel(t, tier.discount)}
              </Text>
              <Button
                icon={<Trash2 size={14} />}
                type='danger'
                theme='borderless'
                disabled={tiers.length <= 1}
                onClick={() =>
                  setTiers((list) => list.filter((_, j) => j !== i))
                }
              />
            </div>
          ))}
          <Button
            icon={<Plus size={14} />}
            disabled={tiers.length >= 20}
            onClick={() => {
              const last = tiers[tiers.length - 1];
              setTiers([
                ...tiers,
                {
                  min_amount: last ? last.min_amount * 2 : 500,
                  discount: last
                    ? Math.max(
                        MIN_DISCOUNT,
                        Number((last.discount - 0.1).toFixed(2)),
                      )
                    : 0.9,
                },
              ]);
            }}
          >
            {t('添加档位')}
          </Button>
        </div>
      </Card>

      <Button theme='solid' type='primary' loading={saving} onClick={save}>
        {t('保存代理设置')}
      </Button>
    </div>
  );
};

export default AgentProgramSettings;
