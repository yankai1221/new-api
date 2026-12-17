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

import React, { useEffect, useState, useMemo, useContext } from 'react';
import { useTranslation } from 'react-i18next';
import { Modal, Typography } from '@douyinfe/semi-ui';
import { getFooterHTML, getLogo, getSystemName } from '../../helpers';
import { StatusContext } from '../../context/Status';

// 自定义页脚 HTML 里写 <a href="#open-source">开源声明</a> 即可把入口放在任意位置；
// 没写时在页脚右侧显示默认入口，保证开源声明始终可以打开。
const CREDITS_ANCHOR = '#open-source';

const creditLinkStyle = { color: 'var(--semi-color-link)' };

// 开源声明弹窗：保留 New API / One API 的署名与 AGPL 许可证信息
export const OpenSourceCreditsModal = ({ visible, onClose, systemName }) => {
  const { t } = useTranslation();
  return (
    <Modal
      title={t('开源声明')}
      visible={visible}
      onCancel={onClose}
      footer={null}
      centered
      width={560}
    >
      <div className='text-sm leading-7 pb-4'>
        <p>
          {t('{{name}} 使用了经过修改的 New API。', {
            name: systemName || 'New API',
          })}
        </p>
        <p>Frontend design and development by New API contributors.</p>
        <p>{t('前端由 New API 贡献者设计和开发。')}</p>
        <p>
          <a
            href='https://github.com/QuantumNous/new-api'
            target='_blank'
            rel='noopener noreferrer'
            style={creditLinkStyle}
          >
            New API
          </a>{' '}
          ©{' '}
          <a
            href='https://github.com/QuantumNous'
            target='_blank'
            rel='noopener noreferrer'
            style={creditLinkStyle}
          >
            QuantumNous
          </a>{' '}
          | {t('基于')}{' '}
          <a
            href='https://github.com/songquanpeng/one-api'
            target='_blank'
            rel='noopener noreferrer'
            style={creditLinkStyle}
          >
            One API
          </a>{' '}
          © 2023{' '}
          <a
            href='https://github.com/songquanpeng'
            target='_blank'
            rel='noopener noreferrer'
            style={creditLinkStyle}
          >
            JustSong
          </a>
        </p>
        <p>
          <a
            href='https://www.gnu.org/licenses/agpl-3.0.html'
            target='_blank'
            rel='noopener noreferrer'
            style={creditLinkStyle}
          >
            {t('AGPL v3.0 协议')}
          </a>
        </p>
      </div>
    </Modal>
  );
};

const FooterBar = () => {
  const { t } = useTranslation();
  const [footer, setFooter] = useState(getFooterHTML());
  const systemName = getSystemName();
  const logo = getLogo();
  const [statusState] = useContext(StatusContext);
  const [creditsVisible, setCreditsVisible] = useState(false);
  const customHasCreditsLink = (footer || '').includes(
    `href="${CREDITS_ANCHOR}"`,
  );

  const creditsLink = (
    <a
      href={CREDITS_ANCHOR}
      onClick={(e) => {
        e.preventDefault();
        setCreditsVisible(true);
      }}
      className='!text-semi-color-text-2 hover:!text-semi-color-primary'
    >
      {t('开源声明')}
    </a>
  );
  const isDemoSiteMode = statusState?.status?.demo_site_enabled || false;

  const loadFooter = () => {
    let footer_html = localStorage.getItem('footer_html');
    if (footer_html) {
      setFooter(footer_html);
    }
  };

  const currentYear = new Date().getFullYear();

  const customFooter = useMemo(
    () => (
      <footer className='relative h-auto py-16 px-6 md:px-24 w-full flex flex-col items-center justify-between overflow-hidden'>
        <div className='absolute hidden md:block top-[204px] left-[-100px] w-[151px] h-[151px] rounded-full bg-[#FFD166]'></div>
        <div className='absolute md:hidden bottom-[20px] left-[-50px] w-[80px] h-[80px] rounded-full bg-[#FFD166] opacity-60'></div>

        {isDemoSiteMode && (
          <div className='flex flex-col md:flex-row justify-between w-full max-w-[1110px] mb-10 gap-8'>
            <div className='flex-shrink-0'>
              <img
                src={logo}
                alt={systemName}
                className='w-16 h-16 rounded-full bg-gray-800 p-1.5 object-contain'
              />
            </div>

            <div className='grid grid-cols-1 sm:grid-cols-2 md:grid-cols-4 gap-8 w-full'>
              <div className='text-left'>
                <p className='!text-semi-color-text-0 font-semibold mb-5'>
                  {t('关于我们')}
                </p>
                <div className='flex flex-col gap-4'>
                  <a
                    href='https://docs.newapi.pro/wiki/project-introduction/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    {t('关于项目')}
                  </a>
                  <a
                    href='https://docs.newapi.pro/support/community-interaction/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    {t('联系我们')}
                  </a>
                  <a
                    href='https://docs.newapi.pro/wiki/features-introduction/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    {t('功能特性')}
                  </a>
                </div>
              </div>

              <div className='text-left'>
                <p className='!text-semi-color-text-0 font-semibold mb-5'>
                  {t('文档')}
                </p>
                <div className='flex flex-col gap-4'>
                  <a
                    href='https://docs.newapi.pro/getting-started/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    {t('快速开始')}
                  </a>
                  <a
                    href='https://docs.newapi.pro/installation/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    {t('安装指南')}
                  </a>
                  <a
                    href='https://docs.newapi.pro/api/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    {t('API 文档')}
                  </a>
                </div>
              </div>

              <div className='text-left'>
                <p className='!text-semi-color-text-0 font-semibold mb-5'>
                  {t('相关项目')}
                </p>
                <div className='flex flex-col gap-4'>
                  <a
                    href='https://github.com/songquanpeng/one-api'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    One API
                  </a>
                  <a
                    href='https://github.com/novicezk/midjourney-proxy'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    Midjourney-Proxy
                  </a>
                  <a
                    href='https://github.com/Calcium-Ion/neko-api-key-tool'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    neko-api-key-tool
                  </a>
                </div>
              </div>

              <div className='text-left'>
                <p className='!text-semi-color-text-0 font-semibold mb-5'>
                  {t('友情链接')}
                </p>
                <div className='flex flex-col gap-4'>
                  <a
                    href='https://github.com/Calcium-Ion/new-api-horizon'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    new-api-horizon
                  </a>
                  <a
                    href='https://github.com/coaidev/coai'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    CoAI
                  </a>
                  <a
                    href='https://www.gpt-load.com/'
                    target='_blank'
                    rel='noopener noreferrer'
                    className='!text-semi-color-text-1'
                  >
                    GPT-Load
                  </a>
                </div>
              </div>
            </div>
          </div>
        )}

        <div className='flex flex-col md:flex-row items-center justify-between w-full max-w-[1110px] gap-6'>
          <div className='flex flex-wrap items-center gap-2'>
            <Typography.Text className='text-sm !text-semi-color-text-1'>
              © {currentYear} {systemName}. {t('版权所有')}
            </Typography.Text>
          </div>

          <div className='text-sm'>{creditsLink}</div>
        </div>
      </footer>
    ),
    [logo, systemName, t, currentYear, isDemoSiteMode],
  );

  useEffect(() => {
    loadFooter();
  }, []);

  // 首次访问时本地还没有缓存页脚，等系统设置加载完成后再更新
  const statusFooterHtml = statusState?.status?.footer_html;
  useEffect(() => {
    if (statusFooterHtml !== undefined && statusFooterHtml !== null) {
      setFooter(statusFooterHtml);
    }
  }, [statusFooterHtml]);

  // 自定义页脚里的 <a href="#open-source"> 点击后打开开源声明弹窗（事件委托）
  const onCustomFooterClick = (e) => {
    const a = e.target.closest && e.target.closest('a');
    if (a && a.getAttribute('href') === CREDITS_ANCHOR) {
      e.preventDefault();
      setCreditsVisible(true);
    }
  };

  return (
    <div className='w-full'>
      {footer ? (
        <footer className='relative h-auto py-4 px-6 md:px-24 w-full flex items-center justify-center overflow-hidden'>
          <div className='flex flex-col md:flex-row items-center justify-between w-full max-w-[1110px] gap-4'>
            <div
              onClick={onCustomFooterClick}
              className='custom-footer na-cb6feafeb3990c78 text-sm !text-semi-color-text-1 flex-1 min-w-0 w-full'
              dangerouslySetInnerHTML={{ __html: footer }}
            ></div>
            {!customHasCreditsLink && (
              <div className='text-sm flex-shrink-0'>{creditsLink}</div>
            )}
          </div>
        </footer>
      ) : (
        customFooter
      )}
      <OpenSourceCreditsModal
        visible={creditsVisible}
        onClose={() => setCreditsVisible(false)}
        systemName={systemName}
      />
    </div>
  );
};

export default FooterBar;
