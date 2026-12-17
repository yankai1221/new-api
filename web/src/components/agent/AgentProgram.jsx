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

import React, { useState } from 'react';
import { Button, Card, Modal, Typography } from '@douyinfe/semi-ui';
import { CheckCircle2, Headphones } from 'lucide-react';

const { Text } = Typography;

// 0.8 -> "8 折"，0.85 -> "8.5 折"，1 -> "无折扣"
export const discountLabel = (t, d) => {
  const v = Number(d || 0);
  if (!v || v >= 1) return t('无折扣');
  return `${parseFloat((v * 10).toFixed(2))} ${t('折')}`;
};

export const formatYuan = (v) =>
  `¥${Number(v || 0).toLocaleString('zh-CN', { maximumFractionDigits: 2 })}`;

// 进货折扣档位表
export const PurchaseTierTable = ({ t, tiers = [], highlightAmount }) => {
  const list = [...tiers].sort((a, b) => a.min_amount - b.min_amount);
  let activeIdx = -1;
  if (highlightAmount > 0) {
    list.forEach((tier, i) => {
      if (highlightAmount >= tier.min_amount) activeIdx = i;
    });
  }
  return (
    <div className='grid grid-cols-2 md:grid-cols-4 gap-2'>
      {list.map((tier, i) => (
        <div
          key={tier.min_amount}
          className='rounded-xl px-3 py-2'
          style={{
            border: '1px solid var(--semi-color-border)',
            background:
              i === activeIdx
                ? 'var(--semi-color-primary-light-default)'
                : 'var(--semi-color-fill-0)',
          }}
        >
          <div
            className='text-xs'
            style={{ color: 'var(--semi-color-text-2)' }}
          >
            {t('单笔满')} {formatYuan(tier.min_amount)}
          </div>
          <div className='text-lg font-semibold'>
            {discountLabel(t, tier.discount)}
          </div>
        </div>
      ))}
    </div>
  );
};

// “联系客服”按钮：点击弹出客服微信二维码。后台未设置二维码时不显示。
export const ContactServiceButton = ({
  t,
  program,
  description,
  size = 'default',
  className = '',
}) => {
  const [visible, setVisible] = useState(false);
  if (!program?.contact_qrcode) return null;
  return (
    <>
      <Button
        theme='solid'
        type='primary'
        size={size}
        className={`!rounded-full ${className}`}
        icon={<Headphones size={14} />}
        onClick={() => setVisible(true)}
      >
        {t('联系客服')}
      </Button>
      <ContactServiceModal
        t={t}
        program={program}
        visible={visible}
        onClose={() => setVisible(false)}
        description={description}
      />
    </>
  );
};

// 客服二维码弹窗
export const ContactServiceModal = ({
  t,
  program,
  visible,
  onClose,
  description,
}) => {
  const qrcode = program?.contact_qrcode;
  if (!qrcode) return null;
  return (
    <Modal
      title={t('联系客服')}
      visible={visible}
      onCancel={onClose}
      footer={null}
      centered
      width={360}
    >
      {description && (
        <Text type='tertiary' className='block mb-3'>
          {description}
        </Text>
      )}
      <div className='flex flex-col items-center pb-4'>
        <img
          src={qrcode}
          alt={t('客服二维码')}
          className='w-56 h-56 object-contain rounded-lg'
          style={{ border: '1px solid var(--semi-color-border)' }}
        />
        <Text type='tertiary' className='mt-3 text-sm text-center'>
          {program?.contact_tip || t('扫码添加客服微信')}
        </Text>
      </div>
    </Modal>
  );
};

// 缴费说明（保留换行），后台设置了客服二维码时附带“联系客服”按钮
export const PaymentNotice = ({ t, text, program, contactDescription }) =>
  text || program?.contact_qrcode ? (
    <div
      className='rounded-xl px-3 py-2 text-sm'
      style={{
        background: 'var(--semi-color-warning-light-default)',
        whiteSpace: 'pre-wrap',
        wordBreak: 'break-all',
      }}
    >
      <div className='font-medium mb-1'>{t('缴费方式')}</div>
      {text}
      {program?.contact_qrcode && (
        <div className='mt-2' style={{ whiteSpace: 'normal' }}>
          <ContactServiceButton
            t={t}
            program={program}
            size='small'
            description={contactDescription}
          />
        </div>
      )}
    </div>
  ) : null;

// 成为代理的介绍卡片
const AgentProgramIntro = ({ t, program }) => {
  if (!program) return null;
  const benefits = [
    t('按进货价拿货、自主定价，客户充值消费的差价归你'),
    t('用进货余额随时自助生成卡密，卖给客户后钱直接进你自己的口袋'),
    t('专属推广链接，通过链接注册或兑换你卡密的客户自动归属到你名下'),
    t('代理后台查看客户、卡密使用和客户消耗数据'),
  ];
  return (
    <Card className='!rounded-2xl shadow-sm border-0 mb-3'>
      <div className='text-center py-2'>
        <div className='text-2xl font-bold'>{t('成为代理商')}</div>
        <Text type='tertiary'>
          {t('开通后拥有自己的代理后台：管理客户、进货、生成卡密。')}
        </Text>
      </div>
      <div className='max-w-xl mx-auto my-4 space-y-2'>
        {benefits.map((b) => (
          <div
            key={b}
            className='flex items-start gap-2 rounded-xl px-3 py-2'
            style={{ background: 'var(--semi-color-fill-0)' }}
          >
            <CheckCircle2
              size={16}
              className='mt-[2px] shrink-0'
              style={{ color: 'var(--semi-color-success)' }}
            />
            <span className='text-sm'>{b}</span>
          </div>
        ))}
      </div>
      <div className='max-w-xl mx-auto space-y-3'>
        <div
          className='flex items-baseline justify-between rounded-xl px-3 py-3'
          style={{ border: '1px solid var(--semi-color-border)' }}
        >
          <div>
            <div className='font-medium'>{t('建站服务费')}</div>
            <Text type='tertiary' className='text-xs'>
              {t(
                '一次性费用，不含进货额度；开通后如因违规被封禁，建站服务费不予退还',
              )}
            </Text>
          </div>
          <div className='text-2xl font-bold'>
            {formatYuan(program.fee_amount)}
          </div>
        </div>
        <div>
          <div className='font-medium mb-2'>
            {t('进货折扣（按单笔进货金额）')}
          </div>
          <PurchaseTierTable t={t} tiers={program.purchase_tiers} />
        </div>
        <PaymentNotice
          t={t}
          text={program.payment_notice}
          program={program}
          contactDescription={t('缴纳建站服务费、开通代理，请联系客服。')}
        />
      </div>
    </Card>
  );
};

export default AgentProgramIntro;
