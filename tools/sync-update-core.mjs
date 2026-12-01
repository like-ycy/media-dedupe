import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
const source=path.resolve(import.meta.dirname,'..');
const workspace=path.dirname(source);
const repos=['media-dedupe','video_cut','video_library','grabber'];
const common=fs.readdirSync(path.join(source,'go/internal/updatecore')).filter(n=>n.endsWith('.go')&&!n.endsWith('_test.go')).map(n=>'go/internal/updatecore/'+n);
common.push('tools/update-ui/update-center.js','tools/verify-update-core.mjs','tools/publish-updates.mjs');
const files=Object.fromEntries(common.map(file=>[file,crypto.createHash('sha256').update(fs.readFileSync(path.join(source,file),'utf8').replace(/\r\n/g,'\n')).digest('hex')]));
const revision=crypto.createHash('sha256').update(JSON.stringify(files)).digest('hex');
for(const repo of repos){const dest=path.join(workspace,repo);for(const file of common){if(repo!=='media-dedupe'){fs.mkdirSync(path.dirname(path.join(dest,file)),{recursive:true});fs.copyFileSync(path.join(source,file),path.join(dest,file))}}
 const ui=repo==='grabber'?'go/frontend/dist/update-center.js':'go/frontend/public/update-center.js';fs.mkdirSync(path.dirname(path.join(dest,ui)),{recursive:true});fs.copyFileSync(path.join(source,'tools/update-ui/update-center.js'),path.join(dest,ui));
 const localFiles={...files,[ui]:files['tools/update-ui/update-center.js']};fs.writeFileSync(path.join(dest,'tools/update-core.lock.json'),JSON.stringify({source:'media-dedupe',revision,files:localFiles},null,2)+'\n');console.log(repo+' synchronized');}
